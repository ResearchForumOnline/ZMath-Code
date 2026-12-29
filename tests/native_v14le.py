"""Exhaust all packed V14 words and their four little-endian alignments."""
from pathlib import Path
from tempfile import TemporaryDirectory
import os
import shlex
import subprocess

SOURCE = """fn packed(i: i64) -> z5:
    return z5(0)

fn payload(i: i64) -> i64:
    return value5(packed(i)) - 16
"""

TEST = r"""
#include <stdio.h>
#include <string.h>
#include "Packed.h"
#define REQUIRE(v) do { if (!(v)) { fprintf(stderr, "failed at %d\n",__LINE__); return 1; } } while (0)
int main(void) {
    zmi_Packed_ports p;
    uint8_t bytes[14];
    memset(&p,0,sizeof p);
    p.buf_packed.data=bytes;
    int accepted=0;
    for (int word=0;word<16384;word++) {
        int rank=-1;
        for(int i=0;i<32;i++) if(zmi_words[i]==word) rank=i;
        for(int j=0;j<8;j++) {
            const size_t end=(size_t)((14*(j+1)+7)/8);
            memset(bytes,j<4 ? 0 : 255,sizeof bytes);
            for(int bit=0;bit<14;bit++) {
                const int k=j*14+bit;
                const uint8_t mask=(uint8_t)(1u<<(k%8));
                if ((unsigned)word & (1u<<bit)) bytes[k/8]|=mask;
                else bytes[k/8]&=(uint8_t)~mask;
            }
            p.buf_packed.len=end;
            zmh_result r=zmh_Packed_payload(&p,j);
            if (rank<0) REQUIRE(r.error==ZMH_V14);
            else {
                REQUIRE(!r.error && r.value==rank-16);
                accepted++;
            }
            p.buf_packed.len=end-1;
            REQUIRE(zmh_Packed_packed(&p,j).error==ZMH_INDEX);
            p.buf_packed.len=sizeof bytes;
            REQUIRE(zmh_Packed_packed(&p,j).error==(rank<0 ? ZMH_V14 : ZMH_OK));
        }
    }
    REQUIRE(accepted==256);
    REQUIRE(zmh_Packed_packed(&p,-1).error==ZMH_INDEX);
    REQUIRE(zmh_Packed_packed(&p,8).error==ZMH_INDEX);
    REQUIRE(zmh_Packed_packed(&p,INT64_MAX).error==ZMH_INDEX);
    p.buf_packed.len=0;
    REQUIRE(zmh_Packed_packed(&p,0).error==ZMH_INDEX);
    p.buf_packed.data=NULL;
    REQUIRE(zmh_Packed_packed(&p,0).error==ZMH_INPUT);
    REQUIRE(zmh_Packed_packed(NULL,0).error==ZMH_INPUT);
    puts("Packed V14, 131072 complete and 131072 truncated reads verified");
    return 0;
}
"""


def main():
    zmath = Path(os.environ["ZMATH"]).resolve(strict=True)
    cc = shlex.split(os.environ.get("CC","cc"))
    with TemporaryDirectory() as folder:
        root = Path(folder)
        (root/"Packed.zm").write_text(SOURCE,encoding="utf8")
        subprocess.run([zmath,"emit-host","Packed.zm","-o","Packed.h","--bind","packed:v14le"],
                       cwd=root,check=True)
        for ext,std in (("c","c17"),("cpp","c++11")):
            source = root/("check."+ext)
            source.write_text(TEST,encoding="utf8")
            app = root/(ext+(".exe" if os.name=="nt" else ".out"))
            subprocess.run([*cc,"-Wall","-Wextra","-Werror","-std="+std,"-O3","-ffp-contract=off",
                            source,"-o",app,"-lm"],cwd=root,check=True)
            subprocess.run([app],cwd=root,check=True,timeout=30)


if __name__=="__main__":
    main()
