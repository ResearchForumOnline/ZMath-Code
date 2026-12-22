"""Check the offline runner against the installed CLI. Optional timings stay unscored."""
from pathlib import Path
import json, os, platform, random, shutil, statistics, subprocess as sp, sys, tempfile, time

root=Path(__file__).resolve().parents[1]
exe=Path(os.environ['ZMATH']).resolve(strict=True)
ext='.exe' if os.name=='nt' else ''
cli_only=sys.platform=='win32' and platform.machine().lower() in ('amd64','x86_64')
timing='--timings' in sys.argv and not cli_only
with tempfile.TemporaryDirectory(prefix='ZMath runner ') as td:
    d=Path(td)
    small=d/('zmath-run'+ext)
    env=dict(os.environ,ZMATH_HOME=str(d/'keys'),ZMATH_SECOND_KEY=str(d/'key2'/'other'),CGO_ENABLED='0')
    env.pop('OPENAI_API_KEY',None)
    deps=sp.check_output(['go','list','-deps','-tags','zmath_runner','.'],cwd=root,env=env,text=True)
    assert not {'net','net/http','crypto/tls'}.intersection(deps.splitlines())
    if cli_only:
        small=None
    elif 'ZMATH_RUNNER' in env:
        small=Path(env['ZMATH_RUNNER']).resolve(strict=True)
    else:
        sp.run(['go','build','-tags','zmath_runner','-trimpath','-buildvcs=false','-ldflags=-s -w','-o',small,'.'],
               cwd=root,check=True,env=env)
    def call(cmd,stdin=b''):
        p=sp.run(cmd,cwd=d,env=env,input=stdin,capture_output=True,timeout=30)
        return p.returncode,p.stdout,p.stderr
    def must(*args):
        rc,out,err=call([exe,*args])
        assert not rc,(args,err)
        return out
    def same(*args,fail=False,stdin=b''):
        r=call([exe,'run',*args],stdin)
        assert bool(r[0])==fail,(args,r)
        if small: assert r==call([small,*args],stdin),(args,r)
        return r
    if small: assert call([small,'--version'])[1]==must('version').replace(b'ZMath Code',b'ZMath Runner')
    if small: assert b'zmath-run' in call([small,'--help'])[1]
    source='fn main(n: i64) -> i64:\n    print!("value=")\n    return n * 2\n'
    f=d/'two numbers.zm'
    f.write_bytes(source.encode())
    assert same(f,'21')[1].strip()==b'value=42'
    same('-','21',stdin=source.encode())
    same(f,fail=True)
    same('missing.zm',fail=True)
    same(f,'bad',fail=True)
    same(root/'examples/chip.zm')
    same(root/'examples/symbols.zm')
    bad=d/'bad.zm'
    for text in ('fn main(:','fn main():\n    assert(0)\n','fn main():\n    while 1:\n        let a = 1\n'):
        bad.write_text(text)
        same(bad,fail=True)
    big=d/'big.zm'
    big.write_bytes(b'#'+b'x'*(1024*1024))
    same(big,fail=True)
    for suffix in ['zmb','zms']:
        build=d/('test.'+suffix)
        must('build',f,'-o',build,*(['--seal'] if suffix=='zms' else []))
        same(build,'12')
        damaged=d/('cut.'+suffix)
        damaged.write_bytes(build.read_bytes()[:-1])
        same(damaged,'12',fail=True)
    must('pkg','add','std:stats')
    task=d/'package.zm'
    task.write_text('use stats\nfn main(n:i64) -> i64:\n    return clamp(n,0,6)\n')
    assert same(task,'22')[1].strip()==b'6'
    lib,=(d/'.zmath/packages').glob('stats-*.zm')
    lib.write_text('print(99)')
    same(task,'22',fail=True)
    print('Runner parity' if small else 'Full CLI on Windows x64', 'passed for source, stdin, arithmetic, simulator, packages, bytecode, sealing, limits and errors.')
    if timing:
        # Use one directory per pair. Launching one binary from a temporary
        # folder and the other from the installed path can bias startup.
        full_pair=d/('full'+ext)
        lite_pair=d/('lite'+ext)
        shutil.copy2(exe,full_pair)
        shutil.copy2(small,lite_pair)
        rng=random.Random(61196)
        results=dict(platform=platform.system(),arch=platform.machine(),full_bytes=exe.stat().st_size,
                     runner_bytes=small.stat().st_size,rows=[])
        for label,args in [('source',[f,'21']),('bytecode',[d/'test.zmb','21']),('simulator',[root/'examples/chip.zm'])]:
            expected=same(*args)
            commands={'full':[full_pair,'run',*args],'runner':[lite_pair,*args]}
            for i in range(-3,41):
                row={'work':label,'rep':i,'ns':{}}
                for kind in rng.sample(list(commands),2):
                    start=time.perf_counter_ns()
                    got=call(commands[kind])
                    duration=time.perf_counter_ns()-start
                    assert got==expected
                    row['ns'][kind]=duration
                if i>=0:results['rows'].append(row)
            print(label,{k:statistics.median(r['ns'][k] for r in results['rows'] if r['work']==label)/1e6 for k in commands})
        dest=root/'build'/'runner.json'
        dest.parent.mkdir(exist_ok=True)
        dest.write_text(json.dumps(results,indent=1)+'\n')
