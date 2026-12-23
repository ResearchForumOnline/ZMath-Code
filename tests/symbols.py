"""Ablation of symbolic labels, pairing and physical codewords."""
from pathlib import Path
from math import comb
from collections import Counter
import os,subprocess as sp, tempfile,csv,json,hashlib
root=Path(__file__).resolve().parents[1]
exe=Path(os.environ['ZMATH']).resolve(strict=True)
with (root/'data/vocabulary.csv').open(encoding='utf8') as f: rows=list(csv.DictReader(f))
assert len(rows)==32
names=['\u22120','\u2212-0','0','+.0','+0','++0']
pairs=[(names.index(row['phase_1']),names.index(row['phase_2'])) for row in rows]
valid=[int(row['V14'],2) for row in rows]
spec=json.loads(sp.check_output([exe,'spec']))['v14']
assert spec['symbols']==names and spec['directions']==['+X','-X','+Y','-Y','+Z','-Z']
assert spec['words']==[dict(payload=i,raw14=valid[i],indices=[a,b],symbols=[names[a],names[b]]) for i,(a,b) in enumerate(pairs)]
assert len(set(pairs))==32
assert all(pairs[31-i]==(x^1,y^1) and valid[31-i]==(valid[i]^0x3ffc) for i,(x,y) in enumerate(pairs))
def stats(words,bits):
    assert len(set(words))==32 and all(0<=x<2**bits for x in words)
    reachable=Counter((x^y).bit_count() for x in words for y in words if x!=y)
    return dict(bits=bits,distance=min(reachable),
                ones=sorted({w.bit_count() for w in words}),
                missed=[reachable[n] for n in range(1,7)],
                totals=[len(words)*comb(bits,n) for n in range(1,7)])
report={k:stats([int(x[k],2) for x in rows],len(rows[0][k])) for k in ('binary','compact','V14','RM14')}
report['two_indices']=stats([a*8+b for a,b in pairs],6)
assert report['V14']['distance']==report['RM14']['distance']==6
assert report['V14']['ones']==[7] and report['V14']['missed']==[0,0,0,0,0,672]
assert report['RM14']['missed'][-1]==224
assert sum(report['V14']['totals'][:5])==111104
# Same words with a scrambled message order retain distance, lose the
# particular fixed XOR relation for taking opposite coordinates.
shuffled=[valid[(i*7)%32] for i in range(32)]
assert stats(shuffled,14)==report['V14']
report['shuffled_mirrors']=sum((w^0x3ffc)==shuffled[31-i] for i,w in enumerate(shuffled))
assert report['shuffled_mirrors']<32
with tempfile.TemporaryDirectory() as td:
    d=Path(td)
    def cli(*args):
        return sp.check_output([exe,*args],cwd=d,timeout=60).decode().replace('\r\n','\n')
    demo=cli('demo','symbols')
    assert '111104' in demo and '3360' in demo and '672' in demo
    cli('lab','interactive.html')
    page=(d/'interactive.html').read_text(encoding='utf8')
    assert page==(root/'docs/mirrors.html').read_text(encoding='utf8')
    for i,w in enumerate(valid):
        a,b=pairs[i]
        assert f'[{a},{b},{w},{31-i}]' in page
    hashes=[]
    for numeric in [False,True]:
        body=['fn main():']
        for x,y in pairs:
            args=f'{x},{y}' if numeric else f'"{names[x]}","{names[y]}"'
            body.append('    print(raw14(pair('+args+')))')
        src=d/('ids.zm' if numeric else 'labels.zm')
        src.write_bytes(('\n'.join(body)+'\n').encode('utf8'))
        art=src.with_suffix('.zmb')
        cli('build',src,'-o',art)
        assert list(map(int,cli('run',art).split()))==valid
        hashes.append(hashlib.sha256(art.read_bytes()).hexdigest())
    assert hashes[0]==hashes[1]
    report['identical_bytecode_sha256']=hashes[0]
    checks=[]
    for i in range(6):
        for j in range(6):
            source='fn main() -> i64 { return value5(pair('+str(i)+','+str(j)+')); }'
            checks.append(json.dumps(dict(action='run',source=source)))
    reply=sp.check_output([exe,'bridge'],input=('\n'.join(checks)+'\n').encode(),timeout=30)
    checked=[json.loads(s) for s in reply.splitlines()]
    assert len(checked)==36
    for k,r in enumerate(checked):
        pair=divmod(k,6)
        assert r['ok']==(pair in pairs)
        if r['ok']:assert r['value']==pairs.index(pair)
print(json.dumps(report,indent=2))
