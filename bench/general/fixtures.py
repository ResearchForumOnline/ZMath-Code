"""Frozen synthetic unsigned bytes and variable-width quoted CSV fields."""
from pathlib import Path
from hashlib import sha256
import json,random

HERE=Path(__file__).resolve().parent
OUT=HERE.parents[1]/'build'/'general'
OUT.mkdir(parents=True,exist_ok=True)

def generate(seed=7042026):
    rng=random.Random(seed)
    raw=rng.randbytes(2**20)
    csv=bytearray()
    for i in range(4096):
        # A row may contain newlines, literal quotes and UTF-8. Its final
        # plain field fills out 256 bytes so a shuffled window starts cleanly.
        row=str(i).encode()
        for _ in range(rng.randrange(3,10)):
            body=rng.choice((b'plain',b'x,y',b'z\nw',b'""',b'',b'no, "maybe"',b'na\xc3\xafve'))
            body+=b'x'*rng.randrange(0,9)
            row+=b',"' + body.replace(b'"',b'""') + b'",'+str(rng.randrange(1000)).encode()
        assert len(row)<=253
        csv+=row+b','+b'-'*(253-len(row))+b'\r\n'
    assert len(csv)==len(raw)
    return {'samples.bin':raw,'quoted.csv':bytes(csv)}

def prepare():
    files=generate()
    meta={k:sha256(v).hexdigest() for k,v in files.items()}
    assert json.loads((HERE/'inputs.json').read_text())==meta
    for k,v in files.items(): (OUT/k).write_bytes(v)
    return meta
