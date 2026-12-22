"""Unscored release parity and I/O diagnostics. Separate from the native protocol."""
from pathlib import Path
from tempfile import TemporaryDirectory
import hashlib
import io
import os
import platform
import random
import subprocess
import sys
import tarfile
import time
import urllib.error
import urllib.request
import zipfile

ROOT = Path(__file__).resolve().parents[2]
# Pinned hashes of the 0.1.6 release, verified independently of the download.
DIGESTS = {
    'linux-amd64': '8233675c36439c645f5608a22854c728bfb617b00aa333ced284907ccdec558a',
    'darwin-arm64': '2b30efa39ca605268d6ef6b1004654a382829ff1d1e931709999d3aef310e0c7',
    'windows-amd64': '5982ddd7e8e9df3faa322af3709d71541990d7f0bfa3b1c1b00ea67c2ec160fd',
}
system = {'win32': 'windows', 'linux': 'linux', 'darwin': 'darwin'}[sys.platform]
cpu = {'amd64': 'amd64', 'x86_64': 'amd64', 'aarch64': 'arm64', 'arm64': 'arm64'}[platform.machine().lower()]
key = system + '-' + cpu
label = 'zmath-0.1.6-' + key
binary = 'zmath.exe' if os.name == 'nt' else 'zmath'
archive = label + ('.zip' if os.name == 'nt' else '.tar.gz')
expected = DIGESTS[key]
if len(sys.argv) == 2:
    data = (Path(sys.argv[1]) / archive).read_bytes()
else:
    url = 'https://github.com/ResearchForumOnline/ZMath-Code/releases/download/v0.1.6/' + archive
    # Retry only transient gateway failures before validation or timing.
    # A corrupted archive must still stop the run immediately.
    for attempt in range(3):
        try:
            with urllib.request.urlopen(url, timeout=45) as response:
                data = response.read(10_000_000)
            break
        except urllib.error.HTTPError as error:
            error.close()
            if attempt == 2 or error.code not in (502, 503, 504):
                raise
            time.sleep(2 ** (attempt + 1))
if hashlib.sha256(data).hexdigest() != expected:
    raise RuntimeError('Unexpected reference archive')
member = label + '/' + binary
if os.name == 'nt':
    with zipfile.ZipFile(io.BytesIO(data)) as source:
        payload = source.read(member)
else:
    with tarfile.open(fileobj=io.BytesIO(data), mode='r:gz') as source:
        payload = source.extractfile(member).read()
env = dict(os.environ)
env.pop('OPENAI_API_KEY', None)
candidate = Path(env['ZMATH']).resolve(strict=True)
with TemporaryDirectory(prefix='ZMath release parity ') as name:
    folder = Path(name)
    reference = folder / binary
    reference.write_bytes(payload)
    reference.chmod(0o755)
    def run(exe, args, raw):
        return subprocess.check_output([exe, 'funnel', *args], input=raw, cwd=folder, env=env, timeout=30)

    rng = random.Random(79412)
    raw = rng.randbytes(1280) + bytes(640) + bytes([255])*640 + rng.randbytes(97)
    v14 = (ROOT/'models/optdigits.v14').read_bytes()
    assert len(v14) >= 1792 and len(v14) % 14 == 0
    flags = ['--v14', '--wire-v14', '--fold', '--reset', '--fast']
    for mask in range(32):
        src = v14 if mask & 1 else raw
        opts = [v for i, v in enumerate(flags) if mask & (1 << i)]
        argv = ['flow', '-', '-o', '-', *opts]
        old = run(reference, argv, src)
        new = run(candidate, argv, src)
        assert old == new, opts
        assert run(candidate, ['unflow', '-', '-o', '-'], old) == src, opts
    print('Matched all 32 stream profiles against 0.1.6 and verified recovery.', flush=True)
    subprocess.run([sys.executable, ROOT/'bench/launch/files.py', reference, candidate],
                   cwd=folder, check=True, env=env, timeout=240)
    result = ROOT/'build/io-results.csv'
    result.parent.mkdir(exist_ok=True)
    result.write_bytes((folder/'io-results.csv').read_bytes())
