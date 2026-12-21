"""One-shot portable reproduction on a GitHub runner with Go, Rust and ziglang."""
from pathlib import Path
import json,os,platform,sys,subprocess as sp,ziglang
root=Path(__file__).resolve().parents[1]
os.chdir(root)
ext='.exe' if os.name=='nt' else ''
os.environ['ZIG']=str(Path(ziglang.__file__).parent/('zig'+ext))
os.environ['ZMATH_CC']=os.environ['ZIG']
os.environ['ZMATH']=str(root/'build'/('zmath'+ext))
from compare import OUT,build,zig,zmath
sp.run(['go','build','-trimpath','-buildvcs=false','-ldflags=-s -w','-o',zmath,'.'],cwd=root,check=True)
print(platform.system(),platform.machine(),flush=True)
meta={'os':platform.system(),'arch':platform.machine(),'versions':[sp.check_output(cmd,text=True).strip() for cmd in (['rustc','-V'],[zig,'version'],['go','version'],[zmath,'version'])]}
print(meta,flush=True)
(OUT/'host.json').write_text(json.dumps(meta,indent=2)+'\n')
def script(name,*args):
    sp.run([sys.executable,root/'bench'/(name+'.py'),*args],cwd=root,check=True)
script('controls')
build([zmath,'fast','task.zm','-o','fast'+ext])
script('batch','--label','host-batch','--fresh','--seed','561197','--reps','31')
script('match','--matched','--fresh','--label','host-latency','--reps','101','--seed','580433')
script('summary',OUT/'host-batch.json',OUT/'host-latency.json')
