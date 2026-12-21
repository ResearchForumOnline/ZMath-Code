"""Check sparse and fully occupied Q sampling independently of the general protocol."""
import hashlib,subprocess as sp,sys,json,os,platform,zipfile,io
from pathlib import Path as P
workspace=P(__file__).resolve().parents[2]
root=workspace/'development-compiler'
old='b158e56be561ec0444cd5389d18b9ee0578ffc55'
out=root/'build'/'automatic'
before=root/'build'/'old'
rev=sp.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
lab=sp.check_output(['git','rev-parse','HEAD'],cwd=workspace,text=True).strip()
data=sp.check_output(['git','archive','--format=zip',old,'--','*.go','go.sum','go.mod','runtime','models','AGENTS.md','studio.html','examples'],cwd=root)
before.mkdir(exist_ok=False,parents=True)
with zipfile.ZipFile(io.BytesIO(data)) as z:
    assert all((before/name).resolve().is_relative_to(before.resolve()) for name in z.namelist())
    z.extractall(before)
def run(*args,cwd=root):
    sp.run(args,cwd=cwd,timeout=240,check=True)
exe='.exe' if os.name=='nt' else ''
a,b=[root/'build'/(key+exe) for key in ('earlier','now')]
for dest,path in ((a,before),(b,root)):
    run('go','build','-buildvcs=false','-trimpath','-ldflags=-s -w','-o',dest,'.',cwd=path)
run(sys.executable,root/'bench/automatic/readout.py',a,b,out,'31')
checks={}
for p in sorted((root/'circuits').glob('*.zq')):
    baseline=sp.check_output([b,'q',p],cwd=root)
    bytecode=root/'build'/(p.stem+'.zmb')
    native=root/'build'/(p.stem+exe)
    run(b,'build',p,'-o',bytecode)
    run(b,'native',p,'-o',native)
    assert baseline==sp.check_output([b,'run',bytecode],cwd=root)==sp.check_output([native],cwd=root)
    checks[p.name]=baseline.decode().strip()
source=root/'build'/'generated.c'
run(b,'emit-bytes',root/'bench/general/task.zm','-o',source)
emitted=hashlib.sha256(source.read_bytes()).hexdigest()
assert emitted=='fbdf90344137e863ca0b0664c7b48c9869712591d0a30c6a63dc0a6b4be127f9'
(out/'host.json').write_text(json.dumps(dict(os=platform.system(),arch=platform.machine(),commit=lab,head=rev,base=old,emitted=emitted,checks=checks)))
