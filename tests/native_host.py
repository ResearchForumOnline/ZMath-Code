"""Compare C17 and C++11 headers to the same fixtures used by the other hosts.

Run with ZMATH set to the built compiler. CC defaults to cc (or use CC="zig cc").
The C test library exports fixed, compiler-checked signatures for ctypes.
"""
from concurrent.futures import ThreadPoolExecutor
import ctypes as ct
import os
from pathlib import Path
import re
import shlex
import subprocess as sp
import sys
import tempfile

import host


class Span(ct.Structure):
    _fields_ = [('data', ct.POINTER(ct.c_int64)), ('len', ct.c_size_t)]


class Result(ct.Structure):
    _fields_ = [('error', ct.c_int), ('line', ct.c_int),
                ('value', ct.c_int64), ('real', ct.c_double)]


EXTRA = """
fn sensor(x: i64) -> f64:
    return f64(x)
fn compute(x: i64) -> f64:
    return sqrt(sensor(x)) + exp(0.0)
fn integer(x: f64) -> i64:
    return i64(x)
fn over(x: f64) -> f64:
    return x*x
fn minus(a: i64, b: i64) -> i64:
    return (a-b) / b
fn shift(x: i64) -> i64:
    return -x
fn local(n: i64) -> i64:
    let a = zeros(n)
    a[n-1] += 4
    return a[n-1]
fn write(a: vec) -> i64:
    a[0] = 12
    return a[0]
fn change(a: vec) -> i64:
    return write(a)
fn word_math(x: i64, y: i64) -> i64:
    let a = z5(x)
    let b = z5(y)
    assert(zreflect(a,7) == ~a)
    assert(zinner(a,a) == 2)
    assert(pair(first(a), second(a)) == a)
    return value5(a * b + ~a)
"""
CHECKS = """
#include "extra.h"
#include "digits.h"
#include "extra.h"
static int probe(void *p, int64_t x, double *out) {
    (void)p;
    *out = x==100 ? HUGE_VAL : (double)x;
    return x!=101;
}
EXPORT int stress(void) {
    zmi_extra_ports ports={NULL,probe};
    int64_t cells[]={33,42};
    zmh_span valid={cells,2}, invalid={NULL,1}, empty={NULL,0};
    if(zmh_extra_compute(&ports,9).real!=4) return 1;
    if(zmh_extra_compute(NULL,9).error!=ZMH_CALLBACK) return 2;
    if(zmh_extra_compute(&ports,100).error!=ZMH_CALLBACK) return 3;
    if(zmh_extra_compute(&ports,101).error!=ZMH_CALLBACK) return 4;
    if(zmh_extra_compute(&ports,-1).error!=ZMH_ARITHMETIC) return 5;
    if(zmh_extra_integer(&ports,9223372036854775808.0).error!=ZMH_ARITHMETIC) return 6;
    if(zmh_extra_integer(&ports,-9223372036854775808.0).value!=INT64_MIN) return 7;
    if(zmh_extra_over(&ports,HUGE_VAL).error!=ZMH_INPUT) return 8;
    if(zmh_extra_over(&ports,1e300).error!=ZMH_ARITHMETIC) return 9;
    if(zmh_extra_minus(&ports,INT64_MAX,-1).value!=INT64_MIN) return 10;
    if(zmh_extra_shift(&ports,INT64_MIN).value!=INT64_MIN) return 11;
    if(zmh_extra_local(NULL,8192).value!=4) return 12;
    if(zmh_extra_local(NULL,8193).error!=ZMH_STORAGE) return 13;
    if(zmh_extra_local(NULL,0).error!=ZMH_INDEX) return 14;
    if(zmh_extra_change(NULL,valid).error!=ZMH_READ_ONLY || cells[0]!=33) return 15;
    if(zmh_extra_change(NULL,invalid).error!=ZMH_INPUT) return 16;
    if(zmh_digits_main(empty,empty).error!=ZMH_ASSERT) return 17;
    for(int x=0;x<32;x++) for(int y=0;y<32;y++) {
        zmh_result r=zmh_extra_word_math(NULL,x,y);
        if(r.error || r.value!=((x*y+(31-x))&31)) return 18;
    }
    return 0;
}
"""
PREAMBLE = """
#include "kernel.h"
#ifdef __cplusplus
#define LINK extern "C"
#else
#define LINK
#endif
#ifdef _WIN32
#define EXPORT LINK __declspec(dllexport)
#else
#define EXPORT LINK __attribute__((visibility("default")))
#endif
"""


def wrappers():
    shapes = {}
    code = [PREAMBLE, CHECKS]
    for name, args in re.findall(r'(?m)^fn (\w+)\(([^)]*)\)', host.source):
        types = re.findall(r':\s*(vec|i64)', args)
        names = [f'a{i}' for i in range(len(types))]
        kinds = ['zmh_span' if t == 'vec' else 'int64_t' for t in types]
        signature = ','.join(t + ' ' + arg for t, arg in zip(kinds, names)) or 'void'
        shapes[name] = [Span if t=='vec' else ct.c_int64 for t in types]
        code.append(f'EXPORT zmh_result call_{name}({signature})'
                    f'{{return zmh_kernel_{name}({",".join(names)});}}')
    return shapes, '\n'.join(code)


def run(d):
    (d/'kernel.zm').write_text(host.source, encoding='utf8')
    (d/'extra.zm').write_text(EXTRA, encoding='utf8')
    for src, out, args in [('kernel.zm','kernel.h',[]), ('extra.zm','extra.h',['--bind','sensor']),
                           (host.root/'models/digit.zm','digits.h',[])]:
        sp.run([host.exe, 'emit-host', src, '-o', out, *args], cwd=d, check=True)
    data = list(host.cases(d))
    shapes, text = wrappers()
    cc = shlex.split(os.environ.get('CC', 'cc'))
    for ext, std in [('c','c17'), ('cpp','c++11')]:
        fn = 'check.' + ext
        (d/fn).write_text(text, encoding='ascii')
        path = d/('host_'+ext+('.dll' if os.name=='nt' else '.so'))
        flags = ['-dynamiclib'] if sys.platform=='darwin' else ['-shared']
        if os.name!='nt':
            flags.append('-fPIC')
        sp.run([*cc, '-std='+std,'-O2','-ffp-contract=off','-Wall','-Wextra','-Werror',*flags,
                fn,'-o',str(path),'-lm'], cwd=d, check=True, timeout=240)
        lib = ct.CDLL(str(path))
        try:
            error = lib.stress()
            assert error==0, (std, error)
            for name, types in shapes.items():
                f = getattr(lib, 'call_'+name)
                f.argtypes, f.restype = types, Result
            checked = skipped = 0
            for name, args, want in data:
                # A typed native call cannot supply the wrong number or type of arguments.
                if (name not in shapes or len(args)!=len(shapes[name]) or
                    any((t is Span)==isinstance(a,int) for t,a in zip(shapes[name],args))):
                    assert want=='err', (name, args, want)
                    skipped += 1
                    continue
                args = [([0]*int(a[1:]) if isinstance(a,str) else a) for a in args]
                native = [Span((ct.c_int64 * len(a))(*a), len(a)) if isinstance(a,list) else a for a in args]
                result = getattr(lib, 'call_'+name)(*native)
                got = 'err' if result.error else result.value
                assert got==want, (name,str(args)[:130],want,got,result.error,result.line)
                checked += 1
            with ThreadPoolExecutor(6) as pool:
                assert set(pool.map(lambda _:lib.stress(), range(48)))=={0}
            print(std, checked, 'typed cases;',skipped,'signature mismatches excluded; concurrent calls passed',flush=True)
        finally:
            if os.name=='nt':
                import _ctypes
                _ctypes.FreeLibrary(lib._handle)


if __name__=='__main__':
    with tempfile.TemporaryDirectory(prefix='zmath_native_') as folder:
        run(Path(folder))
