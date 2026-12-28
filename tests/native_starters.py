"""Run the four shipped native projects. Requires ZMATH and CC (e.g. zig cc)."""
from pathlib import Path
import hashlib
import json
import math
import os
import shlex
import struct
import subprocess as sp
from tempfile import TemporaryDirectory

root = Path(__file__).resolve().parents[1]
cli = Path(os.environ["ZMATH"]).resolve(strict=True)
cc = shlex.split(os.environ.get("CC", "cc"))
suffix = ".exe" if os.name == "nt" else ""

def build(folder, name, lang="c", std="c17"):
    app = folder / (name + "_" + std.replace("+", "p") + suffix)
    sp.run([*cc, "-x",lang,"-std="+std,"-O2","-ffp-contract=off","-Wall","-Wextra",
            "-Werror",name+".c","-o",app,"-lm"],cwd=folder,check=True,timeout=100)
    return app

def check_bits(folder):
    # Compare to Python's independent binary16 and binary32 unpackers.
    # The first 16 bits of a 32-bit float hold a bfloat16 bit pattern.
    (folder/"exhaust.c").write_text(r"""
#include "views.h"
#include <stdio.h>
int main(void) {
    uint16_t word=0;
    zmi_views_ports p={NULL,{&word,1,1,1,1},{&word,1},{&word,1,1,1,1},
                       {NULL,0,0,0,0},{NULL,0,0,0,0},{NULL,0,0,0,0},{NULL,0,0,0,0}};
    FILE *out=fopen("actual.bin","wb");
    if (!out) return 1;
    for (unsigned i=0; i<65536; ++i) {
        word=(uint16_t)i;
        const zmh_result tests[]={zmh_views_activation(&p,0,0),
                                  zmh_views_scale(&p,0),zmh_views_weight(&p,0,0)};
        for(int j=0;j<3;++j) {
            const zmh_result q=tests[j];
            const double value=j==2?(double)q.value:q.real;
            if(fputc(q.error,out)==EOF || fwrite(&value,sizeof value,1,out)!=1) return 2;
        }
    }
    return fclose(out)!=0;
}
""",encoding="ascii")
    sp.run([build(folder,"exhaust")],cwd=folder,check=True,timeout=30)
    codes={w["raw14"] for w in json.loads(sp.check_output([cli,"spec"]))["v14"]["words"]}
    assert len(codes)==32
    with (folder/"actual.bin").open("rb") as result:
        for i in range(65536):
            bits=i.to_bytes(2,"big")
            x=struct.unpack(">e",bits)[0]
            y=struct.unpack(">f",bits+b"\0\0")[0]
            for number in (x,y):
                want=(0,number) if math.isfinite(number) else (1,0.0)
                assert result.read(9)==struct.pack("=Bd",*want), (i,number)
            got=result.read(9)
            assert got==struct.pack("=Bd",0 if i in codes else 7,i if i in codes else 0),i
        assert not result.read(1)
    print("Checked all 65,536 encodings per format for binary16, bfloat16 and V14")

with TemporaryDirectory(prefix="native starters ") as tmp:
    for kind in ("views","device","inference","raster"):
        dest=Path(tmp)/("example "+kind)
        sp.run([cli,"new",kind,dest],check=True,timeout=15)
        original=root/"examples"/kind
        for f in original.iterdir():
            if f.suffix in {".zm",".c",".h",".md"}:
                assert (dest/f.name).read_bytes()==f.read_bytes(),f
        for lang,std in (("c","c17"),("c++","c++11")):
            if kind=="raster" and lang!="c":
                continue  # This demonstration program is C17.
            sp.run([build(dest,"check",lang,std)],cwd=dest,check=True,timeout=60)
        if kind=="views":
            check_bits(dest)
        if kind=="raster":
            sp.run([build(dest,"render"),"scene.ppm"],cwd=dest,check=True,timeout=60)
            pixels=(dest/"scene.ppm").read_bytes()
            assert pixels.startswith(b"P6\n960 540\n255\n") and len(pixels)==len(b"P6\n960 540\n255\n")+960*540*3
            print("Scene SHA-256",hashlib.sha256(pixels).hexdigest())
