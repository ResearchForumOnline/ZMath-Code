"""Cross-check generated modules with the installed CLI and independent V14 table.

CI needs Python and Node. Set ZMATH_HOST_TEST_DIR to an unused directory to
retain the test program, vectors and Check.kt for the Kotlin compiler.
"""
import csv
from pathlib import Path
import os
import subprocess as sp
import sys
import tempfile

root = Path(__file__).resolve().parents[1]
exe = Path(os.environ["ZMATH"]).resolve(strict=True)
source = """fn choose(x: i64, y: i64) -> i64:
    return min(x, y) + max(x, y)
fn check(x: i64):
    assert(x != 0)
fn arithmetic(x: i64, y: i64) -> i64:
    check(y)
    return (x / y) * 1000 + (x // y) * 100 + (x % y) * 10 + pymod(x, y)
fn bitops(x: i64, y: i64) -> i64:
    return (parity64(x) ^ (x << y) ^ (x >> y)) + ctz(x) + popcount(x)
fn loops(x: i64, y: i64) -> i64:
    let n = 0
    for i in range(x, 0, y):
        n += choose(i, y)
    return n
fn within_limit(x: i64, y: i64) -> i64:
    if x == 0 or (y != 0 and x / y > 0):
        return 1
    return 0
fn recur(n: i64) -> i64:
    if n <= 0:
        return 1
    return n * recur(n - 1)
fn word(x: i64) -> i64:
    return v14(x)
fn raw(x: i64) -> i64:
    return unv14(x)
fn packed(x: i64) -> i64:
    return signed5(pack5(x))
fn diagnose(x: i64) -> i64:
    return valid14(x)*100 + recover14(x)
fn main() -> i64:
    return 42
"""

# Every input is a literal decimal string through to the destination's i64 type.
# Include all raw 14-bit patterns, with a separate nearest-word oracle.
def cases(d):
    with (root/"data/vocabulary.csv").open(encoding="utf8") as stream:
        words = [int(r["V14"], 2) for r in csv.DictReader(stream)]
    assert len(words)==len(set(words))==32
    for i,w in enumerate(words):
        yield "word", [i], w
        yield "raw", [w], i
        yield "packed", [i-16], i-16
    for x in range(-1, 16385):
        options=[i for i,w in enumerate(words) if 0<=x<16384 and (w^x).bit_count()<=2]
        assert len(options)<=1
        yield "diagnose", [x], (100 if x in words else 0)+(options[0] if options else -1)
    lo,hi=-(1<<63),(1<<63)-1
    for op, pairs in [
        ("arithmetic",[(7,-3),(-7,3),(-7,-3),(7,3),(lo,-1),(hi,2),(0,1)]),
        ("bitops",[(0,0),(-1,63),(lo,32),(hi,1),(5000000000000003,8)]),
        ("choose",[(hi,1),(lo,-1),(hi,hi),(1,0)]),
        ("loops",[(5,-2),(-100,3),(0,-1),(-1,-1)]),
        ("within_limit",[(0,0),(1,0),(-3,-1),(3,-1)]),
        ("recur",[(1,),(12,),(25,)]), ("main",[()])]:
        for args in pairs:
            out=sp.check_output([exe,"call","kernel.zm",op,*map(str,args)],cwd=d,timeout=30)
            yield op, args, int(out)
    for op,args in [("raw",[0]),("word",[-1]),("word",[32]),("packed",[16]),
                    ("packed",[-17]),("unknown",[]),("choose",[1]),("recur",[65]),
                    ("loops",[1,0]),("loops",[5000000,-1]),("arithmetic",[5,0]),
                    ("bitops",[1,-1]),("bitops",[1,64]),("main",[1])]:
        yield op,args,"err"

def check_packing(d):
    (d/"packing.zm").write_bytes((root/"examples/host/packing.zm").read_bytes())
    for mode, want in [(0, 15), (1, 60)]:
        out = sp.check_output([exe, "call", "packing.zm", "example", "5", "4", "3", str(mode)],
                              cwd=d, timeout=30)
        assert int(out) == want
    sp.run([exe, "emit-host", "packing.zm", "-o", "packing.mjs"], cwd=d, check=True, timeout=30)
    (d/"packing-check.mjs").write_text("""import { zmathNumber } from "./packing.mjs"
import assert from "node:assert/strict"
for (let c = 2; c <= 12; ++c) {
    for (let n = 2; n <= 10; ++n) {
        for (let p = 1; p <= 9; ++p) {
            assert.equal(zmathNumber("example", c, n, p, 0), c * p)
            assert.equal(zmathNumber("example", c, n, p, 1), c * n * p)
        }
    }
}
for (const xs of [[1, 4, 3, 0], [5, 11, 3, 0], [5, 4, 10, 1], [5, 4, 3, 2]]) {
    assert.throws(() => zmathNumber("example", ...xs), RangeError)
}
""", encoding="utf8")
    sp.run(["node", "packing-check.mjs"], cwd=d, check=True, timeout=30)
    print("Checked 891 packing pairs and invalid inputs")

def run(d):
    check_packing(d)
    (d/"kernel.zm").write_text(source,encoding="utf8")
    for name in ["kernel.py","kernel.mjs","ZMathKernel.kt"]:
        sp.run([exe,"emit-host","kernel.zm","-o",name],cwd=d,check=True,timeout=30)
    data=[" ".join(map(str,[op,want,*args])) for op,args,want in cases(d)]
    (d/"cases.txt").write_text("\n".join(data)+"\n",encoding="ascii")
    (d/"check.py").write_text('''from kernel import zmath_call
from pathlib import Path
for row in Path("cases.txt").read_text().splitlines():
    op,want,*xs=row.split()
    try: got=str(zmath_call(op,*map(int,xs)))
    except ValueError: got="err"
    assert got==want,(row,got)
for x in (True,0.5,"5",1<<63,-(1<<63)-1):
    try: zmath_call("choose",x,0)
    except ValueError: continue
    raise AssertionError(x)
''',encoding="utf8")
    (d/"check.mjs").write_text('''import { zmathCall, zmathNumber } from "./kernel.mjs"
import { readFileSync } from "node:fs"
import assert from "node:assert/strict"
for(const row of readFileSync("cases.txt","utf8").trim().split(/\\r?\\n/)){
    const [op,want,...xs]=row.split(" ")
    let got
    try {got=String(zmathCall(op,...xs.map(BigInt)))}
    catch(e){if(!(e instanceof RangeError))throw e;got="err"}
    assert.equal(got,want,row)
}
assert.equal(zmathNumber("choose",3,4),7)
assert.throws(()=>zmathNumber("choose",Number.MAX_SAFE_INTEGER,1),RangeError)
for(const x of [true,0.1,"5",2**53,1n<<63n,-(1n<<63n)-1n]){
    assert.throws(()=>zmathCall("choose",x,0),RangeError)
}
''',encoding="utf8")
    (d/"Check.kt").write_text('''import java.io.File
fun main() {
    val lines=File("cases.txt").readLines()
    for (row in lines) {
        val f=row.split(" ")
        val args=f.drop(2).map{it.toLong()}.toLongArray()
        val got=try {ZMathKernel.call(f[0],*args).toString()} catch (_:IllegalArgumentException) {"err"}
        check(got==f[1]) {"$row returned $got"}
    }
    println("Kotlin checked "+lines.size+" cases")
}
''',encoding="utf8")
    sp.run([sys.executable,"check.py"],cwd=d,check=True,timeout=60)
    sp.run(["node","check.mjs"],cwd=d,check=True,timeout=60)
    print("Python and JavaScript each checked",len(data),"cases")

if __name__=="__main__":
    if "ZMATH_HOST_TEST_DIR" in os.environ:
        folder=Path(os.environ["ZMATH_HOST_TEST_DIR"]).resolve()
        folder.mkdir(parents=True,exist_ok=False)
        run(folder)
    else:
        with tempfile.TemporaryDirectory(prefix="ZMath host ") as td:
            run(Path(td))
