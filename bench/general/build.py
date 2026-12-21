from fixtures import HERE, OUT, prepare, sha256
from pathlib import Path
import sys, json, os, platform, subprocess as sp, ziglang

ROOT = HERE.parents[1]
EXT = '.exe' if os.name=='nt' else ''
ZIG = str(Path(ziglang.__file__).parent/('zig'+EXT))
BIN = OUT/('zmath'+EXT)
NAMES = {'C':'cc','C++':'cp','Rust':'rs','ZMath':'zm'}

def exe(name):
    return str(OUT/(NAMES[name]+EXT))

def build():
    os.chdir(OUT)
    inputs=prepare()
    def run(args):
        sp.run(args,check=True,timeout=240)
    sp.run(['go','build','-trimpath','-buildvcs=false','-ldflags=-s -w','-o',BIN,'.'],cwd=ROOT,check=True)
    output = OUT/'kernel.c'
    if output.exists(): output.unlink()
    run([BIN,'emit-bytes',HERE/'task.zm','-o',output])
    cc=[ZIG,'cc','-O3']
    c17=cc+['-std=c17','-c']
    run(c17+[HERE/'driver.c','-o','driver.o'])
    run(c17+[HERE/'reference.c','-o','cc.o'])
    run(cc+['-x','c++','-std=c++17','-nostdlib++','-c',HERE/'reference.cpp','-o','cp.o'])
    run(['rustc','--edition=2021','--crate-type=lib','--emit=obj','-C','opt-level=3',
         '-C','target-cpu=native','-C','panic=abort',HERE/'reference.rs','-o','rs.o'])
    run(c17+[output,'-o','zm.o'])
    for k,v in NAMES.items():
        run(cc+([] if EXT else ['-pthread'])+['driver.o',v+'.o','-o',exe(k)])
    features=sp.check_output([ZIG,'cc','-O3','-E','-dM',HERE/'driver.c'],text=True)
    info=dict(features=[s for s in features.splitlines() if any(f in s for f in ('__AVX','__SSE','__POPCNT','__PCLMUL','__ARM_FEATURE_DOT','__ARM_NEON'))],os=platform.system(),arch=platform.machine(),version=platform.platform(),
              commit=sp.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip(),
              versions=[sp.check_output(cmd,text=True).strip() for cmd in
                        (['rustc','-V'],[ZIG,'version'],['go','version'],[BIN,'version'])],
              python=platform.python_version(),inputs=inputs,
              binaries={k:sha256(Path(exe(k)).read_bytes()).hexdigest() for k in NAMES},
              emitted=sha256(output.read_bytes()).hexdigest())
    (OUT/'host.json').write_text(json.dumps(info,indent=2)+'\n')
    print(info['os'],info['arch'],info['versions'],flush=True)
    for t in range(1,6):
        results=[int(sp.check_output([exe(k),str(t),'550000','440','1'])) for k in NAMES]
        print(t,results,flush=True)
        if len(set(results))!=1: raise ValueError('Smoke test mismatch')

if __name__=='__main__':
    build()
