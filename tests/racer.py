"""Offline integration checks for Aster and the V14 scheduler examples.

Set ZMATH to a built CLI. Set ZIG to an absolute Zig path, or have one
supported C17 compiler on PATH. Every executable test is headless.
"""
from pathlib import Path
import os, sys, math, tempfile, subprocess as sp

if not __debug__:
    raise SystemExit("Checks require Python assertions.")
root = Path(__file__).resolve().parents[1]
here = root/'examples'/'schedule'
cli = Path(os.environ['ZMATH']).resolve(strict=True)

def run(args, fail=False):
    proc = sp.run(list(map(str,args)), cwd=here, capture_output=True, timeout=750,
                  creationflags=getattr(sp, 'CREATE_NO_WINDOW', 0))
    assert bool(proc.returncode)==fail, (proc.returncode, proc.stdout, proc.stderr)
    return proc.stdout.decode('utf8').strip()

def save(path, data):
    with path.open('x',encoding='utf8',newline='\n') as f:
        f.write(data)

def checks(tmp):
    offsets=[tuple(map(int,x.split())) for x in run([cli,'run','orbit.zm']).splitlines()]
    assert len(set(offsets))==32
    for k,(x,y) in enumerate(offsets):
        assert abs(x)<=15 and abs(y)<=15 and offsets[(k//4)*4+(k+1)%4]==(-y,x)
        theta=(k//4)*math.pi/16+(k%4)*math.pi/2
        r=k//4*2+1
        assert (x,y)==(round(r*math.cos(theta)),round(r*math.sin(theta)))
    # For each of the 800 source samples and all 16 output phases, confirm
    # whether the source lives in a tile displaced by +2 or -2. The specialized
    # CPU mask is valid only if these extremes stay inside the predicted support.
    tips={-2:set(),2:set()}
    events=0
    for x,y in offsets:
        for dx in range(-2,3):
            for dy in range(-2,3):
                for lane in range(16):
                    k=(lane+x+dx)//16
                    assert -2<=k<=2 and -17<=y+dy<=17
                    if abs(k)==2:tips[k].add(y+dy)
                    events+=1
    assert events==12800 and tips=={-2:{1,2,3,4,5},2:{-5,-4,-3,-2,-1}}
    print('12800 source tile cases verified')
    proof=tmp/'proof.zm'
    z=(here/'orbit.zm').read_text('utf8')
    save(proof,z[z.index('fn influence'):]+'\nfn main():\n    for p in range(16):\n        for d in range(-17,18):\n            print(p,d,influence(p,d))\n')
    shift={(p,d):t for p,d,t in [tuple(map(int,l.split())) for l in run([cli,'run',proof]).splitlines()]}
    assert len(shift)==560 and all(v==(p-d)//16 for (p,d),v in shift.items())
    for p in range(16):
        for x,y in offsets:
            for dx in range(-2,3):
                for dy in range(-2,3):
                    hop=shift[p,x+dx]
                    assert abs(hop)<=1 or (hop==-2 and p==0 and -5<=y+dy<=-1) or (hop==2 and p==15 and 1<=y+dy<=5)
                    q=shift[p,dx]
                    assert q==0 or (q==-1 and p<=1) or (q==1 and p>=14)
    print('ZMath tile support proof passed')
    def stencil(name,points):
        return 'static inline uint64_t '+name+'(const uint64_t *p){return '+'+'.join('p[('+str(y)+')*P+('+str(x)+')]' for x,y in points)+';}\n'
    out='static const int coord[32][2]={'+','.join('{%d,%d}'%xy for xy in offsets)+'};\n'
    out+='static const int ordered[32][2]={'+','.join('{%d,%d}'%xy for xy in sorted(offsets,key=lambda xy:xy[::-1]))+'};\n'
    out+=stencil('row_major',sorted(offsets,key=lambda xy:xy[::-1]))
    out+=stencil('rotated',offsets)
    out+=stencil('square',[(x,y) for y in range(-2,3) for x in range(-2,3)])
    # Build the exact support of every four-pixel source cell. For each
    # affected output row, accumulate the masks in its impacted tile columns.
    support={k:set() for k in range(-2,3)}
    for x,y in offsets:
        for dx in range(-2,3):
            for dy in range(-2,3):
                for p in range(16):
                    support[shift[p,x+dx]].add((p//4,y+dy))
    for k in range(-2,3):
        assert support[k]
    for p in range(16):
        for px,py in offsets:
            for dx in range(-2,3):
                for dy in range(-2,3):
                    assert (p//4,py+dy) in support[(p-px-dx)//16]
                    assert p//4 in range(4)
    class_expr=[]
    for hop,terms in support.items():
        refs=['groups[%d][y%+d]'%(g,d) for g,d in sorted(terms)]
        e='('+'|'.join(refs)+')'
        if hop<0:e='('+e+'>>'+str(-hop)+')'
        if hop>0:e='('+e+'<<'+str(hop)+')'
        class_expr.append(e)
    out+='static inline wide reach(int y){return '+'\n | '.join(class_expr)+';}\n'
    print('Projected support sizes',[(key,len(v)) for key,v in support.items()])
    actual=(root/'examples/racer/arms.h').read_text('utf8')
    if len(sys.argv)==3 and sys.argv[1]=='--export':
        save(Path(sys.argv[2]),out)
    assert actual==out, 'stale glow tables'
    folder=tmp/'My Flight'
    run([cli,'new','racer',folder])
    run([cli,'native-game',folder,'--check'])
    game=tmp/('Aster.exe' if os.name=='nt' else 'Aster')
    compiler=['--cc',str(Path(os.environ['ZIG']).resolve(strict=True))] if os.environ.get('ZIG') else []
    run([cli,'native-game',folder,'-o',game,*compiler])
    run([cli,'native-game',folder,'-o',game,*compiler],fail=True)
    for flags in [[],['--glow'],['--single','--glow','--top']]:
        result=run([game,*flags,'--check'])
        assert 'PASS 32' in result, result
        print(' '.join(flags),result)
    seen=set()
    for lens in [[],['--top']]:
        for style in [[],['--glow']]:
            for i,(step,seed) in enumerate([(0,0),(1500,3),(3017,27)]):
                images=[]
                for unit in [[],['--single']]:
                    dst=tmp/('frame-'+str(len(seen))+'-'+str(len(images))+'.ppm')
                    run([game,*lens,*style,*unit,'--frame',dst,step,seed])
                    data=dst.read_bytes()
                    head=b'P6\n640 360\n255\n'
                    assert data.startswith(head) and len(data)==len(head)+640*360*3
                    run([game,'--frame',dst,step,seed],fail=True)
                    assert data==dst.read_bytes()
                    images.append(data)
                assert images[0]==images[1]
                seen.add(images[0])
    assert len(seen)==12
    run([game,'--frame',tmp/'bad.ppm',4101,0],fail=True)
    assert not (tmp/'bad.ppm').exists()
    example=tmp/'Schedule'
    run([cli,'new','schedule',example])
    for stem in ['policy','team','orbit']:
        path=example/(stem+'.zm')
        assert path.read_bytes()==(here/path.name).read_bytes()
        assert run([cli,'run',path])==run([cli,'run',here/path.name])
    for args,want in [
        (['ceiling',4,8],4),(['ceiling',8,4],4),(['ceiling',8,8],6),
        (['keep',100,110,100,1000,1050,1],6),(['keep',100,110,101,1000,1050,1],4)]:
        assert int(run([cli,'call',example/'team.zm',*args]))==want
    run([cli,'call',example/'team.zm','ceiling',8,0],fail=True)
    assert run([cli,'run',example/'team.zm'])=='1'
    assert run([cli,'run',example/'policy.zm'])=='1'
    print('12 replay pairs, both cameras and lighting modes, schedule decisions passed.')

with tempfile.TemporaryDirectory(prefix='zmath-native-') as temp:
    checks(Path(temp))
