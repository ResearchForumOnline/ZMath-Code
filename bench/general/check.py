"""Independent correctness checks on alternate files before timing."""
from build import HERE, OUT, BIN, NAMES,exe
from fixtures import generate
from oracle import Answers
from pathlib import Path
import json,subprocess as sp,tempfile,os,sys
from contextlib import chdir

def check():
    import oracle
    with tempfile.TemporaryDirectory() as d,chdir(d):
        oracle.OUT=Path(d)
        for name,data in generate(817363).items():(Path(d)/name).write_bytes(data)
        answers=Answers()
        src=(HERE/'task.zm').read_text()
        queries=[];expected=[]
        for t in range(1,6):
            for n in [1,4,5,15,16,31,32,63,64,65,127,128,255,256,1023,1024,1025,4097,550000]:
                seed=932038+n
                wanted=answers.answer(t,n,seed)
                for k in NAMES:
                    actual=int(sp.check_output([exe(k),str(t),str(n),str(seed),'1'],timeout=15))
                    assert actual==wanted,(t,n,k,actual,wanted)
                if n<=4097:
                    align=256 if t==5 else 1
                    off=(seed*104729%((2**20-n)//align+1))*align
                    data=Path('quoted.csv' if t==5 else 'samples.bin').read_bytes()[off:off+n]
                    queries.append(json.dumps(dict(action='run',source=src,vectors=[list(data)],args=[t])))
                    expected.append(wanted)
        result=sp.check_output([BIN,'bridge'],input='\n'.join(queries)+'\n',text=True,timeout=45)
        rows=[json.loads(x) for x in result.splitlines()]
        assert len(rows)==len(expected)
        for row,value in zip(rows,expected):
            assert row['ok'] and row.get('value',0)==value,(row,value)
        for k in NAMES:
            got=sp.check_output([exe(k),'3','549923','9719','32'],timeout=15)
            assert list(map(int,got.split()))==[answers.answer(3,549923,9719+i*137) for i in range(32)]
        oracle.OUT=OUT
        print('Passed 380 compiled cases, 90 VM cases and 128 repeated concurrent outputs',flush=True)
if __name__=='__main__':check()
