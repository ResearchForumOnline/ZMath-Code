"""Build and execute both native examples as C17 and C++11."""
import os
from pathlib import Path
import shlex
import subprocess as sp
from tempfile import TemporaryDirectory

src=Path(__file__).resolve().parents[1]/"examples/native"
cli=Path(os.environ["ZMATH"]).resolve(strict=True)
with TemporaryDirectory() as tmp:
    for stem,ports in [("attention","query:f32,key:f32,value:f32,acc:f64,put:f64"),
                       ("meter","sample:i16,pixel:u8")]:
        sp.run([cli,"emit-host",src/(stem+".zm"),"-o",stem+".h","--bind",ports],cwd=tmp,check=True)
    for lang,std in (("c","c17"),("c++","c++11")):
        out=Path(tmp)/(std+(".exe" if os.name=="nt" else ""))
        sp.run([*shlex.split(os.environ.get("CC","cc")),"-x",lang,"-std="+std,
                "-I.","-ffp-contract=off","-Wall","-Wextra","-Werror","-O2",src/"check.c",
                "-o",out,"-lm"],cwd=tmp,check=True)
        sp.run([out],cwd=tmp,check=True,timeout=30)
