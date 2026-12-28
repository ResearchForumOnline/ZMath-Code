"""Build a self-contained static playground. No API keys, app server or analytics."""
import argparse,base64,hashlib,json,os,shutil,subprocess,re
from html import escape
from pathlib import Path
root=Path(__file__).resolve().parents[1]
os.chdir(root)
args=argparse.ArgumentParser()
args.add_argument('--out',default='dist/pages')
args.add_argument('--wasm')
args.add_argument('--offline',action='store_true',help='also build the single-file, offline Directions playground')
opts=args.parse_args()
dest=Path(opts.out)
dest.mkdir(parents=True,exist_ok=True)
if opts.wasm:
    shutil.copyfile(opts.wasm,dest/'zmath.wasm')
else:
    subprocess.run(['go','build','-trimpath','-buildvcs=false','-ldflags=-s -w','-o',str(dest/'zmath.wasm'),'.'],env=dict(os.environ,GOOS='js',GOARCH='wasm',CGO_ENABLED='0'),check=True)
sdk=Path(subprocess.check_output(['go','env','GOROOT'],text=True).strip())
shutil.copyfile(sdk/'lib/wasm/wasm_exec.js',dest/'wasm_exec.js')
for f in ('LICENSE','LICENSE-GO','LICENSE-TERM','LICENSE-SYS','NOTICE'):
    shutil.copyfile(f,dest/(f+'.txt'))
(dest/'.nojekyll').touch()
shutil.copyfile(root/'docs/mirrors.html',dest/'mirrors.html')
def sample(name):
    return (root/'examples'/f'{name}.zm').read_text(encoding='utf8')
kinds=['website','app','chip']
cfg={'samples':{n:sample(n) for n in kinds},'kind':'website','version':'0.1.14','browser':True,'models':[{'Name':'Offline','ID':'local','Input':0,'Output':0}],'extras':{n:sample(n) for n in ['rose','ledger','bell','zero','hello','likeness','entangle','codebook','geometry','signed']}}
html=(root/'studio.html').read_text('utf8').replace('__ZM_SETTINGS__',json.dumps(cfg).replace('<',r'\u003c'))
head="""<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'self' 'wasm-unsafe-eval' 'unsafe-inline'; connect-src 'self'; frame-src 'self'; style-src 'unsafe-inline'; img-src data:; form-action 'none'; base-uri 'none'"><script src="wasm_exec.js"></script>
<script>
const runtime=new Go();
let ready=fetch('zmath.wasm').then(r=>{if(!r.ok)throw Error('Compiler download failed');if(typeof WebAssembly.instantiateStreaming==='function'&&(r.headers.get('content-type')||'').trim().toLowerCase()==='application/wasm')return WebAssembly.instantiateStreaming(r,runtime.importObject);return r.arrayBuffer().then(b=>WebAssembly.instantiate(b,runtime.importObject))}).then(({instance})=>{runtime.run(instance);if(!window.zmathRun)throw Error('WebAssembly could not start.')})
async function dispatchWasm(body){await ready;return window.zmathRun(body)}
</script>"""
# Keep stable paths for older pages, and give every fresh page cache keys
# for its exact runtime, compiler and scripts. This matters on rolling deploys.
def asset_url(name):
    digest = hashlib.sha256((dest/name).read_bytes()).hexdigest()[:16]
    return f"{name}?v={digest}"

for name in ("wasm_exec.js", "zmath.wasm"):
    if head.count(name) != 1:
        raise RuntimeError(f"unexpected loader reference for {name}")
    head = head.replace(name, asset_url(name))
html=html.replace('</head>',head+'</head>').replace('Stop Studio with Ctrl+C in its terminal.','The compiler runs in your browser. For the optional OpenAI agent install the desktop version.').replace('ZMath Code Studio</title>','ZMath Code • Browser playground</title>')
footer="""<p style="margin-bottom:45px"><a style="color:#8cefd9" href="mirrors.html">Explore the six symbols</a> · Runs locally in WebAssembly · <a style="color:#8cefd9" href="https://github.com/ResearchForumOnline/ZMath-Code">Code &amp; install</a> · <a style="color:#8cefd9" href="https://github.dev/ResearchForumOnline/ZMath-Code">Edit on github.dev</a> · <a style="color:#8cefd9" href="NOTICE.txt">Attribution</a></p>"""
scripts=[]
def external(match):
    name=f"playground-{len(scripts)}.js"
    scripts.append(name)
    (dest/name).write_text(match[1],encoding="utf8",newline="\n")
    return f'<script src="{asset_url(name)}"></script>'
html=re.sub(r'<script>(.*?)</script>',external,html,flags=re.S)
if len(scripts)!=2:raise RuntimeError("unexpected playground script count")
html=html.replace("'wasm-unsafe-eval' 'unsafe-inline'", "'wasm-unsafe-eval'")
(dest/'index.html').write_text(html.replace('</main>',footer+'</main>'),encoding='utf8',newline='\n')

if opts.offline:
    # Preserve the editor, VM and sandbox. Only the compiler loader differs.
    # Hash the exact UTF-8 script bodies and prohibit all network connections.
    encoded=base64.b64encode((dest/'zmath.wasm').read_bytes()).decode('ascii')
    loader=(dest/scripts[0]).read_text(encoding='utf8')
    start=loader.index('fetch(')
    end=loader.index('.then(({instance})')
    loader=loader[:start]+"WebAssembly.instantiate(Uint8Array.from(atob('"+encoded+"'),c=>c.charCodeAt(0)),runtime.importObject)"+loader[end:]
    client=(dest/scripts[1]).read_text(encoding='utf8')
    previous=json.dumps(cfg).replace('<',r'\u003c')
    cfg['kind']='chip'
    cfg['extras']['chip']=cfg['samples']['chip']
    cfg['samples']['chip']=sample('geometry')
    pos=client.index('select(cfg.kind)')
    client=client[:pos]+"find('#gallery').value='geometry';\n"+client[pos:]
    if client.count(previous)!=1:
        raise ValueError('Review embedded playground settings')
    client=client.replace(previous,json.dumps(cfg).replace('<',r'\u003c'))
    offline=html
    offline=offline.replace('<strong>AI chip</strong><span>Run a classifier</span>',
        '<strong>Directions</strong><span>Compare signed axes</span>')
    offline=offline.replace('<option value="geometry">','<option value="chip">AI chip classifier</option><option value="geometry">')
    offline=offline.replace('</style>','@media(max-width:600px){#code{white-space:pre-wrap;overflow-wrap:anywhere;font-size:14px;padding:12px}#prompt{font-size:16px}}</style>',1)
    hashes=[]
    for name,source in [('wasm_exec.js',(dest/'wasm_exec.js').read_text(encoding='utf8')),
                        ('playground-0.js',loader),('playground-1.js',client)]:
        if '</script' in source.lower():
            raise ValueError('Unsafe closing tag in '+name)
        tag=f'<script src="{asset_url(name)}"></script>'
        if offline.count(tag)!=1:
            raise ValueError('Unexpected script markup for '+name)
        source=source.replace('\r\n','\n').replace('\r','\n')
        offline=offline.replace(tag,'<script>'+source+'</script>')
        hashes.append("'sha256-"+base64.b64encode(hashlib.sha256(source.encode()).digest()).decode()+"'")
    policy="script-src 'self' 'wasm-unsafe-eval'; connect-src 'self';"
    if offline.count(policy)!=1:
        raise ValueError('Review offline policy')
    offline=offline.replace(policy,"script-src 'wasm-unsafe-eval' "+' '.join(hashes)+"; connect-src 'none';")
    credits='\n\n'.join((dest/(f+'.txt')).read_text(encoding='utf8') for f in ('NOTICE','LICENSE','LICENSE-GO','LICENSE-SYS','LICENSE-TERM'))
    offline=offline.replace('</main>','<details><summary>Offline edition · credits and licenses</summary><pre>'+escape(credits)+'</pre></details></main>',1)
    (dest/'zmath-offline.html').write_text(offline,encoding='utf8',newline='\n')
