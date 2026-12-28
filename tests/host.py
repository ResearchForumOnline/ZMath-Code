"""Cross-check generated modules with the installed CLI and independent V14 table.

Requires Python, Node and Go. Set ZMATH_HOST_TEST_DIR to an unused directory
to retain the fixtures and compile Check.kt with ZMathKernel.kt there.
"""
import csv
import json
from pathlib import Path
import os
import subprocess as sp
import sys
import tempfile

root = Path(__file__).resolve().parents[1]
exe = Path(os.environ["ZMATH"]).resolve(strict=True)
# Exercise the actual example functions on all four hosts, keeping our own main.
packing = root/"examples/host/packing.zm"
score = root/"examples/host/score.zm"
source = packing.read_text(encoding="utf8").partition("fn main(")[0] + score.read_text(encoding="utf8") + """
fn choose(x: i64, y: i64) -> i64:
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
fn read_at(data: vec, index: i64) -> i64:
    return data[index]
fn difference(left: vec, i: i64, right: vec, j: i64) -> i64:
    return read_at(left, i) - read_at(right, j)
fn reverse_difference(i: i64, a: vec, j: i64, b: vec) -> i64:
    return difference(b, j, a, i)
fn endpoint_delta(data: vec) -> i64:
    return difference(data, len(data) - 1, data, 0)
fn sizes(a: vec, b: vec) -> i64:
    return len(a) * 100000 + len(b)
fn product(inputs: vec, weights: vec, i: i64) -> i64:
    return signed5(read_at(inputs, i)) * (unv14(read_at(weights, i)) - 16)
fn mixed_dot(inputs: vec, bias: i64, weights: vec) -> i64:
    assert(len(inputs) == len(weights))
    let total = bias
    for i in range(len(inputs)):
        total += product(inputs, weights, i)
    return total
fn dot_budget(a: vec, count: i64) -> i64:
    let total = 0
    for i in range(count):
        total += raw_score(a, 0, a)
    return total
fn main() -> i64:
    return 42
"""

def vector_cases(words):
    lo,hi=-(1<<63),(1<<63)-1
    yield "read_at", [[lo, hi], 0], lo
    yield "read_at", [[lo, hi], 1], hi
    yield "reverse_difference", [1, [2, 17], 0, [80, 3, 4]], 63
    yield "reverse_difference", [0, [1], 0, [lo]], hi
    yield "endpoint_delta", [[hi, 5, lo]], 1
    yield "mixed_dot", [[], lo, []], lo
    # pack5 inputs use two's complement. ZChip weights use offset-16.
    yield "mixed_dot", [[words[3], words[28]], 0, [words[11], words[18]]], -23
    yield "mixed_dot", [[words[1]], hi, [words[17]]], lo
    signed = range(-16, 16)
    inputs = [words[x & 31] for x in signed]
    yield "mixed_dot", [inputs, 7, words], 7 + sum(x*x for x in signed)
    yield "raw_score", [[3,-4],0,[-5,2]], -23
    yield "packed_score", [[words[3],words[28]],0,[words[27],words[2]]], -23
    yield "raw_score", [[lo,hi],-1,[-1,-1]], 0
    yield "raw_score", [[hi,hi],0,[hi,hi]], 2
    yield "packed_score", [inputs,7,inputs], 7 + sum(x*x for x in signed)
    for name in ["raw_score","packed_score"]:
        yield name, [[],hi,[]], hi
        yield name, [[words[2]],1,[]], "err"
        yield name, [[],1,[words[0]]], "err"
    # Invalid late elements must never produce a partial sum or trigger recovery.
    for bad in [0, words[0]^1, lo, hi, -1, words[1] + (1 << 32)]:
        for left,right in [(bad,words[2]),(words[1],bad)]:
            yield "packed_score", [[words[3],left],0,[words[4],right]], "err"
    for x in signed:
        for w in signed:
            yield "mixed_dot", [[words[x & 31]], 0, [words[w+16]]], x*w
            yield "packed_score", [[words[x & 31]], 0, [words[w & 31]]], x*w

    # "zN" is a vector of N zeroes, keeping large boundary fixtures compact.
    yield "read_at", ["z65536", 65535], 0
    yield "endpoint_delta", ["z65536"], 0  # Aliases in helpers share one caller input.
    yield "sizes", ["z65535", [1]], 6553500001
    yield "sizes", [[], "z65536"], 65536
    yield "raw_score", ["z32768", 1, "z32768"], 1
    yield "dot_budget", ["z65536", 15], 0
    yield "dot_budget", ["z65536", 16], "err"
    for args in [([],0), ([1],-1), ([1],1), ([1],lo), ([1],hi), ([1],1<<32),
                 ("z65537",0), ([1],), ([1],0,[]), (42,0), ([1],[0])]:
        yield "read_at", args, "err"
    yield "sizes", ["z32768", "z32769"], "err"
    yield "sizes", ["z65536", [0]], "err"
    yield "choose", [[2], 3], "err"
    yield "endpoint_delta", [[]], "err"
    yield "reverse_difference", [0, [1], 1, [2]], "err"
    for args in [([words[1]],0,[]), ([0],0,[words[16]]), ([words[1]],0,[0])]:
        yield "mixed_dot", args, "err"

def check_vm(d, vectors):
    # Compare the hand-computed examples with the native VM through its JSON
    # bridge. The host-only size and argument checks have their own contract.
    examples = [(op,args,want) for op,args,want in vectors
                if want != "err" and all(type(a) in (int,list) for a in args)]
    requests = (json.dumps(dict(action="run", source=source, entry=op,
                                args=[a for a in args if type(a) is int],
                                vectors=[a for a in args if type(a) is list]))
                for op,args,want in examples)
    responses = sp.check_output([exe, "bridge"], cwd=d, timeout=60, text=True,
                                input="\n".join(requests)+"\n")
    for case, line in zip(examples, responses.splitlines(), strict=True):
        reply = json.loads(line)
        assert reply["ok"] and reply["value"]==case[2], (case,reply)
    print("VM verified", len(examples), "results including both sets of 1024 signed products")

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
    for c in range(2,13):
        for n in range(2,11):
            for p in range(1,10):
                yield "example", [c,n,p,0], c*p
                yield "example", [c,n,p,1], c*n*p
    for args in [(1,4,3,0), (5,11,3,0), (5,4,10,1), (5,4,3,2)]:
        yield "example", args, "err"
    vectors = list(vector_cases(words))
    check_vm(d, vectors)
    yield from vectors

def check_packing(d):
    (d/"packing.zm").write_bytes(packing.read_bytes())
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

def token(arg):
    # Only v and z introduce vectors. A bare v represents an empty vector.
    return "v"+",".join(map(str,arg)) if isinstance(arg,list) else str(arg)

def run(d):
    check_packing(d)
    (d/"kernel.zm").write_text(source,encoding="utf8")
    for name in ["kernel.py","kernel.mjs","kernel.cjs","kernel.js","ZMathKernel.kt","kernel.go"]:
        sp.run([exe,"emit-host","kernel.zm","-o",name],cwd=d,check=True,timeout=30)
    data=[" ".join([op,str(want),*map(token,args)]) for op,args,want in cases(d)]
    (d/"cases.txt").write_text("\n".join(data)+"\n",encoding="ascii")
    (d/"check.py").write_text('''from kernel import zmath_call
from pathlib import Path
def decode(x):
    if x.startswith("z"): return [0]*int(x[1:])
    if x.startswith("v"): return list(map(int,x[1:].split(","))) if x[1:] else []
    return int(x)
for row in Path("cases.txt").read_text().splitlines():
    op,want,*xs=row.split()
    args=list(map(decode,xs))
    variants=[args]
    if any(isinstance(a,list) for a in args):
        variants.append([tuple(a) if isinstance(a,list) else a for a in args])
    for values in variants:
        try: got=str(zmath_call(op,*values))
        except ValueError: got="err"
        assert got==want,(row,got)
    if len(variants)>1:
        assert args==list(map(decode,xs)),row
def reject(op,*args):
    try: zmath_call(op,*args)
    except ValueError: return
    raise AssertionError((op,args))
for x in (True,0.5,"5",1<<63,-(1<<63)-1):
    reject("choose",x,0)
    reject("read_at",[1,x],0)
    reject("read_at",(1,x),0)
for x in (None,"123",b"123",range(3),{0:1},[[1]]):
    reject("read_at",x,0)
reject("read_at",0,[1])
''',encoding="utf8")
    (d/"check.mjs").write_text('''import { zmathCall, zmathNumber } from "./kernel.mjs"
import { readFileSync } from "node:fs"
import assert from "node:assert/strict"
function decode(x) {
    if (x.startsWith("z")) return Array(Number(x.slice(1))).fill(0n)
    if (x.startsWith("v")) return x.length===1 ? [] : x.slice(1).split(",").map(BigInt)
    return BigInt(x)
}
for(const row of readFileSync("cases.txt","utf8").trim().split(/\\r?\\n/)){
    const [op,want,...xs]=row.split(" ")
    const args=xs.map(decode)
    const variants=[args]
    if(args.some(Array.isArray)) {
        variants.push(args.map(x=>Array.isArray(x) ? BigInt64Array.from(x) : x))
    }
    for(const values of variants){
        let got
        try {got=String(zmathCall(op,...values))}
        catch(e){if(!(e instanceof RangeError))throw e;got="err"}
        assert.equal(got,want,row)
        for(let i=0;i<values.length;i++) {
            if(typeof values[i]!=="bigint") assert.deepEqual(Array.from(values[i]),decode(xs[i]),row)
        }
    }
}
assert.equal(zmathNumber("choose",3,4),7)
assert.equal(zmathNumber("read_at",[1,2n,3],1),2)
assert.throws(()=>zmathNumber("read_at",[1n<<62n],0),RangeError)
assert.throws(()=>zmathNumber("choose",Number.MAX_SAFE_INTEGER,1),RangeError)
for(const x of [true,0.1,"5",2**53,1n<<63n,-(1n<<63n)-1n]){
    assert.throws(()=>zmathCall("choose",x,0),RangeError)
    assert.throws(()=>zmathCall("read_at",[1,x],0),RangeError)
}
for(const x of [null,"12",[[1]],[1,,3],new Int32Array([1]),new BigUint64Array([1n])]){
    assert.throws(()=>zmathCall("read_at",x,0),RangeError)
}
assert.throws(()=>zmathCall("read_at",0,[1]),RangeError)
''',encoding="utf8")
    (d/"Check.kt").write_text('''import java.io.File
fun main() {
    val lines=File("cases.txt").readLines()
    for (row in lines) {
        val f=row.split(" ")
        val scalars=mutableListOf<Long>()
        val vectors=mutableListOf<LongArray>()
        for (x in f.drop(2)) {
            when(x.first()) {
                'v' -> vectors.add(if(x=="v") longArrayOf() else x.drop(1).split(",").map{it.toLong()}.toLongArray())
                'z' -> vectors.add(LongArray(x.drop(1).toInt()))
                else -> scalars.add(x.toLong())
            }
        }
        val args=scalars.toLongArray()
        val before=vectors.map{it.copyOf()}
        val got=try {
            if (vectors.isEmpty()) ZMathKernel.call(f[0],*args).toString()
            else ZMathKernel.callWithVectors(f[0],args,*vectors.toTypedArray()).toString()
        } catch (_:IllegalArgumentException) {"err"}
        check(got==f[1]) {"$row returned $got"}
        check(vectors.indices.all{before[it].contentEquals(vectors[it])}) {"$row changed an input"}
    }
    println("Kotlin checked "+lines.size+" cases")
}
''',encoding="utf8")
    (d/"check.go").write_text(r'''package main

import (
    "fmt"
    "os"
    "slices"
    "strconv"
    "strings"
)

func number(s string) int64 {
    n, err := strconv.ParseInt(s, 10, 64)
    if err != nil {
        panic(err)
    }
    return n
}

func main() {
    data, err := os.ReadFile("cases.txt")
    if err != nil {
        panic(err)
    }
    for _, row := range strings.Split(strings.TrimSpace(string(data)), "\n") {
        f := strings.Fields(row)
        var args []int64
        var vectors, before [][]int64
        for _, x := range f[2:] {
            var v []int64
            switch x[0] {
            case 'v':
                if len(x) > 1 {
                    for _, item := range strings.Split(x[1:], ",") {
                        v = append(v, number(item))
                    }
                }
            case 'z':
                v = make([]int64, number(x[1:]))
            default:
                args = append(args, number(x))
                continue
            }
            vectors = append(vectors, v)
            before = append(before, slices.Clone(v))
        }
        result, err := ZMathCall(f[0], args, vectors...)
        got := strconv.FormatInt(result, 10)
        if err != nil {
            got = "err"
        }
        if got != f[1] {
            panic(fmt.Sprintf("%s returned %s (%v)", row, got, err))
        }
        for i := range vectors {
            if !slices.Equal(before[i], vectors[i]) {
                panic("changed input: " + row)
            }
        }
    }
}
''',encoding="utf8")
    sp.run([sys.executable,"-B","check.py"],cwd=d,check=True,timeout=60)
    sp.run(["node","check.mjs"],cwd=d,check=True,timeout=60)
    check=(d/"check.mjs").read_text(encoding="utf8")
    direct='import { zmathCall, zmathNumber } from "./kernel.mjs"'
    assert check.count(direct)==1
    scripts={
        "cjs": 'import api from "./kernel.cjs"; const {zmathCall,zmathNumber}=api',
        "classic": 'import {runInThisContext} from "node:vm"; '
                   'const src=readFileSync("kernel.js","utf8"); runInThisContext(src); '
                   'const api=globalThis.ZMath_kernel; assert.throws(()=>runInThisContext(src)); '
                   'const {zmathCall,zmathNumber}=api',
    }
    for mode,loader in scripts.items():
        path="check-"+mode+".mjs"
        (d/path).write_text(check.replace(direct,loader+"; assert.ok(Object.isFrozen(api))"),encoding="utf8")
        sp.run(["node",path],cwd=d,check=True,timeout=90)
    sp.run(["go","run","check.go","kernel.go"],cwd=d,check=True,timeout=120)
    print("Python, ES modules, classic browser scripts, CommonJS and Go each checked",len(data),"cases")

if __name__=="__main__":
    if "ZMATH_HOST_TEST_DIR" in os.environ:
        folder=Path(os.environ["ZMATH_HOST_TEST_DIR"]).resolve()
        folder.mkdir(parents=True,exist_ok=False)
        run(folder)
    else:
        with tempfile.TemporaryDirectory(prefix="ZMath host ") as td:
            run(Path(td))
