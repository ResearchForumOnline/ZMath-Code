"""Public end-to-end acceptance suite, run from any directory with ZMATH set to an absolute path."""
from pathlib import Path
import random, os, subprocess, sys, tempfile, zipfile, shutil, json
base=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(base/'bindings/python'))
from zmath_code import ZMath
exe=os.environ.get("ZMATH","zmath")
with tempfile.TemporaryDirectory() as temp:
    root=Path(temp)
    env=dict(os.environ,ZMATH_HOME=str(root/'keys'),ZMATH_SECOND_KEY=str(root/'b/key'))
    env.pop("OPENAI_API_KEY",None)
    def run(*args,fail=False):
        r=subprocess.run(list(map(str,args)),capture_output=True,env=env,timeout=120)
        assert bool(r.returncode)==fail,(args,r.stderr.decode(errors='replace')[:1000])
        return r.stdout.replace(b'\r\n',b'\n')
    for kind in ('website','app','chip'):
        folder=root/kind
        run(exe,'new',kind,folder)
        run(exe,'new',kind,folder,fail=True)
        assert (folder/'AGENTS.md').is_file()
        if kind=='website':
            run(exe,'web',folder/'main.zm','-o',folder/'test.html')
            assert (folder/'test.html').read_bytes()==(folder/'index.html').read_bytes()
    assert not (root/'keys').exists()
    text='✧β<> 2026\\word "quotes"\r\n'*6500
    src='fn main():\n'+''.join('    print!('+json.dumps(text[i:i+1900],ensure_ascii=False)+')\n' for i in range(0,len(text),1900))
    (root/'page.zm').write_text(src,encoding='utf8')
    run(exe,'web',root/'page.zm','-o',root/'page.html')
    assert (root/'page.html').read_bytes()==text.encode()
    print('Exact multi-fragment web output verified')
    matrix={'app':[17,3],'ledger':[72,2],'functions':[50000],'distance':[8000]}
    native=0
    for file in sorted((base/'examples').glob('*.zm')):
        if file.stem=='rank':continue
        args=matrix.get(file.stem,[])
        ref=run(exe,'run',file,*args)
        for suffix in ('.zmb','.zms'):
            path=root/(file.stem+suffix)
            run(exe,'build',file,'-o',path,*(['--seal'] if suffix=='.zms' else []))
            run(exe,'check',path)
            assert ref==run(exe,'run',path,*args),file
            run(exe,'build',file,'-o',path,fail=True)
        if '--portable' not in sys.argv:
            output=root/(file.stem+('.exe' if os.name=='nt' else '-native'))
            run(exe,'native',file,'-o',output)
            assert ref==run(output,*args),file
            native+=1
        print('PASS',file.name,flush=True)
    (root/'b/key').rename(root/'b/missing')
    run(exe,'run',root/'zero.zms',fail=True)
    assert not (root/'b/key').exists()
    with ZMath() as z:
        rng=random.Random(1973)
        for _ in range(1500):
            a,b,c=[rng.randint(-1000,1000) for i in range(3)]
            b=b or 1
            expected=(a//b)*c+(a%b)
            actual=z.call("def calc(a: int,b: int,c: int) -> int:\n    return (a//b)*c + a%b\n",a,b,c,entry="calc",language="py")
            assert actual==expected,(a,b,c,actual,expected)
        assert z.dot([5,3],[4,-4])==8
        word=z.request('fn main() -> z5 { return pair("-0","0"); }')
        assert word["value"]=="00001 [−0, 0] 01110001011001"
        assert word["word"]==dict(payload=1,raw14=0b01110001011001,indices=[0,2],symbols=["−0","0"])
        assert z.call("fn main(a:vec,b:vec)->i64{return zalign(a,b);}",[word["word"]["raw14"]],[0b10001110100101])==-2
        try:
            import numpy as np
        except ImportError:
            print("NumPy not installed, optional checks skipped")
        else:
            for n in range(100):
                a=np.arange(n,dtype=np.int64)
                assert z.dot(a,2*a)==np.dot(a,2*a)
            print('100 NumPy comparisons passed')
    print(native,'native executables. 1500 Python arithmetic cases. All checks passed.')
