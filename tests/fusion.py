"""Unscored differential tests, compiled with the same C17 frontend as the byte release checks."""
from pathlib import Path
import os, subprocess as sp, tempfile, ziglang
root=Path(__file__).resolve().parents[1]
ext='.exe' if os.name=='nt' else ''
zig=Path(ziglang.__file__).parent/('zig'+ext)
exe=Path(os.environ['ZMATH']).resolve(strict=True)
with tempfile.TemporaryDirectory(prefix='zmath grid ') as d:
    tmp=Path(d)
    sp.run([exe,'emit-bytes',root/'bench/general/task.zm','-o',tmp/'vector.c'],check=True)
    out=tmp/('check'+ext)
    sp.run([zig,'cc','-O3','-std=c17','-I',tmp,root/'tests/fusion.c','-o',out],check=True)
    sp.run([out],check=True,timeout=60)
    for task in (1,4,5):
        for n in (0,5,127,128,1023,1024,8193,1048576):
            failed=sp.run([out,str(task),str(n)],capture_output=True,timeout=15)
            assert failed.returncode==1 and not failed.stdout and failed.stderr.strip()==b'zmath: execution budget exceeded', (task,n,failed)
    print('All 24 insufficient-budget cases stopped correctly.')
    for task in range(1,6):
        for n in (0,5,127,128,1023,1024,8193,1048576):
            failed=sp.run([out,str(task),str(n),'entry'],capture_output=True,timeout=15)
            assert failed.returncode==1 and not failed.stdout and failed.stderr.strip()==b'zmath: execution budget exceeded', (task,n,failed)
    print('All 40 entry points one unit below their required budget stopped correctly.')

    for a,b,n in ((0,0,33),(33,33,0),(0,16,16),(17,0,16),(1,32,1)):
        sp.run([out,str(a),str(b),str(n),'span'],check=True,timeout=15)
    hi=2**63-1
    for a,b,n in ((-1,0,1),(0,-1,1),(0,0,-1),(0,0,-2**63),
                  (0,17,17),(17,0,17),(33,0,1),(0,34,0),
                  (hi,hi,hi),(1,0,hi),(0,hi,1),(hi,0,1)):
        failed=sp.run([out,str(a),str(b),str(n),'span'],capture_output=True,timeout=15)
        assert failed.returncode==1 and not failed.stdout and failed.stderr.strip()==b'zmath: invalid byte span',(a,b,n,failed)
    print('Five valid and twelve invalid byte endpoints verified, including signed extremes.')
