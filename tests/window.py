"""Compare dynamic vector bounds, return values, errors and remaining fuel."""
import os
from pathlib import Path
import subprocess as sp
import tempfile
import ziglang

SUFFIX = ".exe" if os.name == "nt" else ""
ZIG = Path(ziglang.__file__).parent / ("zig" + SUFFIX)
COMPILER = Path(os.environ["ZMATH"]).resolve(strict=True)

PROGRAM = """fn main(a: vec, start: i64) -> i64:
    let result = 13
    for i in range(start,len(a)-2):
        result += a[i-2] + u16le(a,i+1)
    return result
"""
DRIVER = r"""#include "native.c"
static uint8_t bytes[1048576];
int main(int argc,char **argv){
    if(argc!=4)return 2;
    for(int i=0;i<1048576;i++)bytes[i]=(uint8_t)(i*37+3);
    int n=atoi(argv[1]);
    I start=strtoll(argv[2],NULL,10),fuel=strtoll(argv[3],NULL,10);
    if(n<0 || n>1048576)return 2;
    V v={n?bytes:NULL,n};
    I result=f0(&fuel,v,start);
    printf("%" PRId64 " %" PRId64 "\n",result,fuel);
    return 0;
}
"""

def replay():
    with tempfile.TemporaryDirectory(prefix="zmath bounds ") as td:
        root = Path(td)
        source = root / "bounds.zm"
        source.write_text(PROGRAM, encoding="utf-8")
        programs = []
        for mode in ("1", "0"):
            folder = root / mode
            folder.mkdir()
            header = folder / "native.c"
            sp.run([COMPILER, "emit-bytes", source, "-o", header],
                   env={**os.environ, "ZMATH_SCALAR": mode}, check=True)
            assert ("Checked window start." in header.read_text()) == (mode == "0")
            driver = folder / "main.c"
            driver.write_text(DRIVER, encoding="utf-8")
            exe = folder / ("bounds" + SUFFIX)
            sp.run([ZIG, "cc", "-O3", "-std=c17", driver, "-o", exe], check=True)
            programs.append(exe)

        def compare(n, start, fuel):
            runs = [sp.run([p, str(n), str(start), str(fuel)], timeout=15,
                           capture_output=True) for p in programs]
            results = [(p.returncode, p.stdout, p.stderr) for p in runs]
            assert results[0] == results[1], (n, start, fuel, results)
            code, out, err = results[0]
            assert (code == 0 and out and not err) or (code == 1 and err and not out)
            return (code, out, err)

        calls = 0
        for n in [0, 1, 3, 4, 5, 67, 1025, 1048576]:
            for start in sorted({-(1 << 63), -1, 0, 1, 2, 3, n-3, n, n+1, (1 << 63)-1}):
                ok, out, err = compare(n, start, 50000000)
                calls += 1
                if start < n-2 and start < 2:
                    assert ok == 1, (n, start, out, err)
                    continue
                assert ok == 0
                value, left = map(int, out.split())
                if start >= n-2:
                    assert value == 13
                needed = 50000000 - left
                assert compare(n, start, needed)[1].split() == [str(value).encode(), b'0']
                assert compare(n, start, needed-1)[2].strip() == b'zmath: execution budget exceeded'
                calls += 2
        print(f"Checked {calls} scalar/optimized pairs at dynamic window boundaries.")

if __name__ == "__main__":
    replay()
