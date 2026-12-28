"""Test the exact candidate binary on a host, outside any timed benchmark."""
from pathlib import Path
import os
import runpy
import subprocess as sp
import sys
import tempfile

root = Path(__file__).resolve().parents[1]
exe = Path(os.environ["ZMATH"]).resolve(strict=True)
assert b"ZMath Code 0.1.10 " in sp.check_output([exe, "version"])
suite = root / "bench" / "practical"
sys.path.insert(0, str(suite))
import build

# Run the ordinary comparison tests on this executable without replacing
# an existing checkout's compiler, probes, or benchmark data.
with tempfile.TemporaryDirectory(prefix="zmath release ") as scratch:
    tmp = Path(scratch)
    build.BIN = exe
    build.OUT = tmp
    example = root / "docs" / "byte-kernel"
    source = tmp / "lines.c"
    count = tmp / ("count" + build.EXT)
    sp.run([exe, "emit-bytes", example / "lines.zm", "-o", source], check=True)
    sp.run([build.ZIG, "cc", "-std=c17", "-O3", source, example / "count.c", "-o", count], check=True)
    assert sp.check_output([count]).strip() == b"2"
    print("Packaged byte-buffer example returned 2", flush=True)
    runpy.run_path(str(root/"tests"/"fusion.py"),run_name="__main__")
    runpy.run_path(str(root/"tests"/"window.py"),run_name="__main__")
    runpy.run_path(str(root/"tests"/"stride.py"),run_name="__main__")
    try:
        for test in ("check.py", "vectors.py", "sparse.py"):
            runpy.run_path(str(suite / test), run_name="__main__")
    finally:
        os.chdir(root)
