"""Mirror scorer and controls. Use Python 3.12, digits.zip, a new JSON and optional ZMath binary.
UCI Optdigits, E. Alpaydin and C. Kaynak (1998), https://doi.org/10.24432/C50P49,
CC BY 4.0. The 80 centers are rounded means of centered training pixels.
"""
import io,math,json,subprocess,csv,zipfile,platform,random,sys,time,statistics as st,hashlib
from pathlib import Path
from compare_pixels import digest,score
here=Path(__file__).resolve().parent
def main():
    if not __debug__:raise ValueError('Use Python with assertions enabled')
    data=Path(sys.argv[1])
    out=Path(sys.argv[2])
    if out.exists():raise ValueError('Use a new file name')
    exe=Path(sys.argv[3]).resolve() if len(sys.argv)>3 else here.parent/'zmath.exe'
    assert digest(data)=='0d7b054fea010270e9b3f06411c654c5e59547732ad626381980baffe0a23fb0'
    with zipfile.ZipFile(data) as z:
        X=[list(map(int,r)) for r in csv.reader(io.StringIO(z.read('optdigits.tes').decode())) if r]
    assert len(X)==1797 and all(len(x)==65 for x in X)
    labels=[x.pop() for x in X]
    centers=[[i+8 for i in c] for c in json.loads((here/'8-centers.json').read_text())]
    assert len(centers)==80 and all(len(c)==64 for c in centers)
    assert all(0<=v<=16 for c in X+centers for v in c)
    model=sum(centers,[])
    sq=[i*i for i in range(17)]
    sine=[round(1e9*math.sin(i*math.pi/32)**2) for i in range(17)]
    truth={'square':[score(x,centers,sq) for x in X],'mirror':[score(x,centers,sine) for x in X]}
    source={k:(here/(k+'.zm')).read_text(encoding='utf-8') for k in ['square','mirror-score','mirror-lanes','mirror-trig']}
    def requests(rows,c=model):
        return {k:(json.dumps(dict(action='run',source=v,vectors=[sum(rows,[]),c]),separators=(',',':'))+'\n').encode() for k,v in source.items()}
    p=subprocess.Popen([exe,'bridge'],stdin=subprocess.PIPE,stdout=subprocess.PIPE)
    def run(blob,expected):
        start=time.perf_counter_ns()
        p.stdin.write(blob)
        p.stdin.flush()
        data=p.stdout.readline()
        elapsed=(time.perf_counter_ns()-start)/1e6
        answer=json.loads(data)
        if not answer['ok']:raise ValueError(answer['error'])
        assert list(map(int,answer['output'].split()))==expected
        return elapsed
    rng=random.Random(176114)
    rows=[]
    try:
        for start in range(0,len(X),64):
            for k,v in requests(X[start:start+64]).items():
                run(v,truth[k.split('-')[0]][start:start+64])
        for v in range(1,16):
            weights=[0 if v>=8 else 16]*5120
            weights[9*64:11*64]=[v-1]*64+[v+1]*64
            for b in requests([[v]*64],weights).values():run(b,[0])
        for y in (0,8,16):
            for b in requests([[y]*64],[y]*5120).values():run(b,[0])
        for rep in range(-2,31):
            start=rng.randrange(len(X)-63)
            blobs=requests(X[start:start+64])
            order=rng.sample(list(blobs),len(blobs))
            times={k:run(blobs[k],truth[k.split('-')[0]][start:start+64]) for k in order}
            if rep>=0:rows.append(dict(first=start,order=order,ms=times))
    finally:
        p.stdin.close()
        assert p.wait(timeout=15)==0
    info=dict(os=platform.system(),arch=platform.machine(),exe=digest(exe),dataset=digest(data),centers=digest(here/'8-centers.json'),
        source={k:hashlib.sha256(v.encode()).hexdigest() for k,v in source.items()},examples=len(X),ties=18,windows=31,batch=64,
        correct={k:sum(a==b for a,b in zip(v,labels)) for k,v in truth.items()},medians={k:st.median(r['ms'][k] for r in rows) for k in source})
    info['vs']={}
    for k in ['square','mirror-score','mirror-trig']:
        ratios=[r['ms'][k]/r['ms']['mirror-lanes'] for r in rows]
        ci=sorted(st.median(rng.choices(ratios,k=31)) for _ in range(5000))
        info['vs'][k]=dict(median=st.median(ratios),low=ci[124],high=ci[4874],wins=sum(r>1 for r in ratios))
    out.write_text(json.dumps(dict(info=info,rows=rows),indent=2))
    print(info['os'],info['correct'],info['medians'],info['vs'])
if __name__=='__main__':main()
