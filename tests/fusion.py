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
