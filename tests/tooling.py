"""Run the built CLI, including the debugger, packages and real LSP frames."""
import json,os,re,subprocess as sp,tempfile
from pathlib import Path
from io import BytesIO
exe=Path(os.environ['ZMATH']).resolve(strict=True)
with tempfile.TemporaryDirectory(prefix='ZMath project ') as td:
    root=Path(td)
    def run(*args,stdin='',fail=False):
        p=sp.run([exe,*args],capture_output=True,input=stdin.encode(),cwd=root,timeout=30)
        assert bool(p.returncode)==fail,(args,p.stdout,p.stderr)
        return (p.stdout+p.stderr).decode().replace('\r\n','\n')
    import hashlib
    task=Path(__file__).resolve().parents[1]/'bench/general/task.zm'
    run('emit-bytes',task,'-o','generated.c')
    assert hashlib.sha256((root/'generated.c').read_bytes()).hexdigest()=='7faaee0a10abdf3c35eab29dcd9c15e7245c7c499ce3da54a0888d18cf8c19de'
    circuit=Path(__file__).resolve().parents[1]/'circuits/directions.zq'
    text=run('emit-cqasm',circuit)
    assert text.startswith('version 3.0\nqubit[3] q') and text.endswith('b = measure q\n')
    run('emit-cqasm',circuit,'-o','first.cq')
    run('emit-cqasm',circuit,'-o','first.cq',fail=True)
    run('emit-cqasm',circuit,'-o','wrong.zm',fail=True)
    run('emit-cqasm',task,fail=True)
    assert (root/'first.cq').read_text()==text
    assert '8192' in run('demo','geometry')
    signed = run('demo','signed')
    assert 'ZMath reads 0' in signed and 'ZChip reads -16' in signed and '3 x weight = 15' in signed
    assert json.loads(run('v14','check','--json')) == dict(ok=True,action='check',valid=32,invalid=16352,products=1024)
    assert json.loads(run('v14','inspect','3629','--json'))['zchip-offset16'] == -16
    assert 'not a primary' in run('v14','inspect','3628',fail=True)
    run('pkg','add','std:zchip_signed')
    assert 'zchip_signed 1.1.0' in run('pkg','list')
    run('pkg','verify')
    run('pkg','remove','zchip_signed')
    snippets=json.loads((Path(__file__).resolve().parents[1]/'editors/vscode/snippets.json').read_text(encoding='utf8'))
    by_prefix={s['prefix']:s['body'] for s in snippets.values()}
    for prefix,expected in [('zmdirection','Direction score 0'),('zmrecover','00111'),('zmsigned','zchip-offset16 12382')]:
        lines=by_prefix[prefix]
        source='fn main():\n'+''.join('    '+re.sub(r'\$\{[0-9]+:([^}]+)\}',r'\1',s)+'\n' for s in lines if s!='$0')
        (root/'snippet.zm').write_bytes(source.encode())
        assert expected in run('run','snippet.zm')
    run('pkg','add','std:stats')
    assert 'stats 1.0.0' in run('pkg','list')
    run('pkg','verify')
    run('pkg','add',Path(__file__).resolve().parents[1]/'examples/ramps')
    run('pkg','remove','ramps')
    file=root/'main.zm'
    src=('use stats\nfn twice(n:i64) -> i64:\n    let y = n*2\n    return y\n'
         'fn main(x:i64) -> i64:\n    let v = twice(x)\n    return clamp(v,0,50)\n')
    file.write_text(src)
    assert run('run',file,'21').strip()=='42'
    run('build',file,'-o','main.zmb')
    assert run('run','main.zmb','55').strip()=='50'
    transcript=run('debug',file,'21',stdin='b 4\ns\nstack\nc\nlocals\nprint y\nout\nlocals\nc\n')
    for expected in ['#0 twice','#1 main','y (i64) = 42','v (i64) = 42','Result 42']:
        assert expected in transcript,transcript
    assert 'twice |' not in run('debug',file,'21',stdin='next\nc\n')
    assert 'Result' not in run('debug',file,'21',stdin='q\n')
    assert 'VM instructions' in run('profile',file,'21')
    uri=file.as_uri()
    frames=bytearray()
    def send(method,params=None,mid=None):
        request=dict(jsonrpc='2.0',method=method,params=params or {})
        if mid is not None:request['id']=mid
        b=json.dumps(request,ensure_ascii=False).encode()
        frames.extend(f'Content-Length: {len(b)}\r\n\r\n'.encode()+b)
    send('initialize',mid=0)
    doc=dict(uri=uri,version=1)
    send('textDocument/didOpen',dict(textDocument=dict(doc,text=src)))
    query=dict(textDocument=doc,position=dict(line=5,character=14))
    for n,name in enumerate(['hover','definition','completion','documentSymbol'],1):
        send('textDocument/'+name,query,n)
    for version,source in [(2,'fn main():\n    print(missing)\n'),(3,src)]:
        send('textDocument/didChange',dict(textDocument=dict(doc,version=version),contentChanges=[dict(text=source)]))
    send('textDocument/didClose',dict(textDocument=doc))
    send('shutdown',mid=5)
    send('exit')
    buf=BytesIO(sp.check_output([exe,'lsp'],input=bytes(frames),timeout=25,cwd=root))
    messages={}
    diags=[]
    while line:=buf.readline():
        n=int(line.split(b':')[1])
        assert buf.readline()==b'\r\n'
        row=json.loads(buf.read(n))
        if 'id' in row:messages[row['id']]=row['result']
        else:diags.append(row['params']['diagnostics'])
    assert messages[0]['capabilities']['textDocumentSync']==1
    assert 'twice' in messages[1]['contents']['value']
    assert messages[2]['range']['start']['line']==1
    assert {'clamp','dot8','twice','zalign','phasedot','recover14'}.issubset({x['label'] for x in messages[3]})
    assert [x['name'] for x in messages[4]]==['twice','main']
    assert messages[5] is None
    assert list(map(len,diags))==[0,1,0,0],diags
    lib,=(root/'.zmath/packages').glob('stats-*.zm')
    lib.write_text('print(123)')
    assert 'SHA-256' in run('run',file,'21',fail=True)
    run('pkg','remove','stats')
    assert 'missing' in run('check',file,fail=True)
    assert run('run','main.zmb','1').strip()=='2'
    print('Passed package pinning, compiled portability, stepping, stack, locals, profiler and LSP checks.')
