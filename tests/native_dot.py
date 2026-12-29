"""Exercise nested f32 reductions on generated native code. No model required."""
from pathlib import Path
import os
import shlex
import subprocess
import tempfile

SOURCE = """fn signal_at(i: i64) -> f64:
    return 0.0
fn coeff(i: i64) -> f64:
    return 0.0
fn score(n: i64, base: i64, row: i64) -> f64:
    let s = 0.0
    for j in range(n):
        s += signal_at(base+j) * coeff(row+j)
    return s
fn broadcast(n: i64, p: i64, q: i64) -> f64:
    let a = 0.0
    let b = 0.0
    for j in range(n):
        let v = signal_at(j)
        a += v * coeff(p+j)
        b += v * coeff(q+j)
    return a - b
fn energy(n: i64, row: i64) -> f64:
    let plus = 0.0
    let minus = 0.0
    for j in range(n):
        let a = signal_at(j)
        let b = coeff(row+j)
        let u = a+b
        let v = a-b
        plus += u*u
        minus += v*v
    return 0.25*(plus-minus)
"""

HARNESS = r"""
#include "Dot.h"
#include <stdio.h>
#include <string.h>
#define REQUIRE(x) do { if (!(x)) { fprintf(stderr,"bad check at %d\n",__LINE__); return 1; } } while (0)
static int same(double expected, zmh_result actual) {
    return !actual.error && !memcmp(&actual.real,&expected,sizeof expected);
}
int main(void) {
    zmi_Dot_ports p;
    float x[1024], w[2048];
    memset(&p,0,sizeof p);
    p.buf_signal_at.data=x; p.buf_signal_at.len=1024;
    p.buf_coeff.data=w; p.buf_coeff.len=2048;
    for(int i=0;i<1024;i++) x[i]=(float)((i*611%419-211)/7.25);
    for(int i=0;i<2048;i++) w[i]=(float)((i*127%881-441)/11.1);
    x[15]=-0.0f; x[17]=0.0f;
    for(int n=0;n<=1024;n++) {
        double a=0,b=0,c=0,hi=0,lo=0;
        for (int j=0;j<n;j++) {
            const double v=x[j],q=w[j+1024];
            a+=v*(double)w[j]; b+=v*q;
            c+=(double)x[1024-n+j]*(double)w[j];
            hi+=(v+q)*(v+q); lo+=(v-q)*(v-q);
        }
        REQUIRE(same(c,zmh_Dot_score(&p,n,1024-n,0)));
        REQUIRE(same(a-b,zmh_Dot_broadcast(&p,n,0,1024)));
        REQUIRE(same(0.25*(hi-lo),zmh_Dot_energy(&p,n,1024)));
    }
    REQUIRE(zmh_Dot_score(NULL,0,0,0).error==0);
    REQUIRE(zmh_Dot_score(NULL,4,0,0).error==ZMH_INPUT);
    REQUIRE(zmh_Dot_score(&p,1024,1,0).error==ZMH_INDEX);
    REQUIRE(zmh_Dot_score(&p,1024,0,-1).error==ZMH_INDEX);
    REQUIRE(zmh_Dot_broadcast(&p,2,0,INT64_MAX).error==ZMH_INDEX);
    REQUIRE(zmh_Dot_energy(&p,2,2047).error==ZMH_INDEX);
    for (int j=0;j<1024;j++) {
        float old=x[j];
        x[j]=NAN;
        REQUIRE(zmh_Dot_score(&p,1024,0,0).error==ZMH_INPUT);
        REQUIRE(zmh_Dot_broadcast(&p,1024,0,1024).error==ZMH_INPUT);
        REQUIRE(zmh_Dot_energy(&p,1024,0).error==ZMH_INPUT);
        x[j]=old;
    }
    w[0]=INFINITY;
    REQUIRE(zmh_Dot_broadcast(&p,8,0,-1).error==ZMH_INPUT);
    REQUIRE(zmh_Dot_energy(&p,8,0).error==ZMH_INPUT);
    p.buf_coeff.len=SIZE_MAX;
    REQUIRE(zmh_Dot_score(&p,2,0,0).error==ZMH_INPUT);
    puts("Checked dot products and paired energies passed");
    return 0;
}
"""


def main():
    compiler = Path(os.environ["ZMATH"]).resolve(strict=True)
    cc = shlex.split(os.environ.get("CC", "cc"))
    with tempfile.TemporaryDirectory() as d:
        tmp = Path(d)
        (tmp/"probe.zm").write_text(SOURCE, encoding="utf8")
        subprocess.run([compiler, "emit-host", "probe.zm", "-o", "Dot.h", "--bind",
                        "signal_at:f32,coeff:f32"], cwd=tmp, check=True)
        text = (tmp/"Dot.h").read_text(encoding="utf8")
        if text.count("Checked f32 dot prefix") != 2 or text.count("Checked f32 paired energy prefix") != 1:
            raise AssertionError("Expected three accelerated loops")
        for ext,std in [("c","c17"),("cpp","c++11")]:
            src = tmp/("probe."+ext)
            src.write_text(HARNESS, encoding="utf8")
            executable = tmp/(ext+(".exe" if os.name=="nt" else ".out"))
            subprocess.run([*cc, "-std="+std, "-Wall", "-Wextra", "-Werror", "-O3",
                            "-fno-fast-math", "-ffp-contract=off", src, "-o", executable, "-lm"],
                           cwd=tmp, check=True)
            subprocess.run([executable],cwd=tmp,check=True,timeout=30)


if __name__=="__main__":
    main()
