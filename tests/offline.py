"""Build a portable playground. Check the exact script hashes and compiler."""
import base64,hashlib,json,re,subprocess as sp,sys,tempfile
from pathlib import Path

root=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory() as d:
    path=Path(d)
    sp.run([sys.executable,'tools/pages.py','--offline','--out',d],cwd=root,check=True)
    page=(path/'zmath-offline.html').read_text(encoding='utf8')
    assert "connect-src 'none'" in page and '<script src=' not in page
    assert '<option value="signed">' in page
    scripts=re.findall(r'<script>(.*?)</script>',page,re.S)
    assert len(scripts)==3
    for client in (scripts[2], (path/'playground-1.js').read_text(encoding='utf8')):
        settings,_=json.JSONDecoder().raw_decode(client.split('const cfg=',1)[1])
        assert settings['extras']['signed']==(root/'examples/signed.zm').read_text(encoding='utf8')
    for src in scripts:
        digest=base64.b64encode(hashlib.sha256(src.encode()).digest()).decode()
        assert f"'sha256-{digest}'" in page
    assert 'fetch(' not in scripts[1]
    payload=re.search(r"atob\('([A-Za-z0-9+/=]+)'\)",scripts[1])[1]
    assert base64.b64decode(payload,validate=True)==(path/'zmath.wasm').read_bytes()
    normal=(path/'index.html').read_text(encoding='utf8')
    assert "connect-src 'self'" in normal and normal.count('<script src=')==3
    assert (path/'playground-0.js').read_text(encoding='utf8').count('fetch(')==1
    # Use a local Node runtime with the same loader as the offline page.
    test="""globalThis.window=globalThis;
require('./wasm_exec.js');
"""+scripts[1]+"""
ready.then(async()=>{
 const source=require('fs').readFileSync(process.argv[2],'utf8');
 const raw=await dispatchWasm(JSON.stringify({action:'run',source,project:'chip'}));
 if (!JSON.parse(raw).output.includes('8192 shared reflections')) throw Error('geometry mismatch');
 const signed=require('fs').readFileSync(process.argv[3],'utf8');
 const result=JSON.parse(await dispatchWasm(JSON.stringify({action:'run',source:signed,project:'chip'})));
 if (!result.ok || !result.output.includes('ZChip reads -16') || !result.output.includes('3 x weight = 15')) throw Error('signed V14 mismatch');
 console.log('Offline compiler and script digests verified');
}).catch(e=>{console.error(e);process.exitCode=1})
"""
    (path/'replay.cjs').write_text(test,encoding='utf8')
    sp.run(['node',path/'replay.cjs',root/'examples/geometry.zm',root/'examples/signed.zm'],cwd=path,check=True,timeout=60)
