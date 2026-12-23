"""Build a self-contained static playground. No API keys, app server or analytics."""
import argparse,json,os,shutil,subprocess,re,hashlib
from pathlib import Path
root=Path(__file__).resolve().parents[1]
os.chdir(root)
args=argparse.ArgumentParser()
args.add_argument('--out',default='dist/pages')
args.add_argument('--wasm')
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
cfg={'samples':{n:sample(n) for n in kinds},'kind':'website','version':'0.1.7','browser':True,'models':[{'Name':'Offline','ID':'local','Input':0,'Output':0}],'extras':{n:sample(n) for n in ['rose','ledger','bell','zero','hello','likeness','entangle','codebook','geometry']}}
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
