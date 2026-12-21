"""Reproduce the mirror test with Python 3.12 and ZMath Q. See Mirrored pixels.md.
The centers are derived from UCI Optdigits by E. Alpaydin and C. Kaynak (1998).
CC BY 4.0, https://doi.org/10.24432/C50P49. Centered training data and clustered means.
"""
import argparse,csv,hashlib,io,json,math,subprocess,zipfile
from pathlib import Path
here=Path(__file__).resolve().parent
def digest(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def score(image,centers,loss):
    costs=[sum(loss[abs(u-v)] for u,v in zip(image,c)) for c in centers]
    return min((c,j%10) for j,c in enumerate(costs))[1]
def main():
    ap=argparse.ArgumentParser()
    ap.add_argument('dataset',type=Path)
    ap.add_argument('destination',type=Path)
    ap.add_argument('--exe',type=Path,default=here.parent/'zmath.exe')
    args=ap.parse_args()
    exe=args.exe.resolve(strict=True)
    if not __debug__:raise ValueError('Enable assertions for verification')
    assert digest(args.dataset)=='0d7b054fea010270e9b3f06411c654c5e59547732ad626381980baffe0a23fb0'
    with zipfile.ZipFile(args.dataset) as z:
        X=[list(map(int,r)) for r in csv.reader(io.StringIO(z.read('optdigits.tes').decode('ascii'))) if r]
    assert len(X)==1797 and all(len(x)==65 for x in X)
    labels=[x.pop() for x in X]
    centers=[[i+8 for i in c] for c in json.loads((here/'8-centers.json').read_text())]
    assert len(centers)==80 and all(len(c)==64 for c in centers)
    assert all(0<=v<=16 for c in X+centers for v in c)
    out=args.destination
    if out.exists():raise ValueError('Choose a new output directory')
    pairs=subprocess.check_output([exe,'run',here/'all-pairs.zm']).decode().splitlines()
    assert len(pairs)==1024
    error=0
    for j,s in enumerate(pairs):
        a,b,p,v=s.split()
        assert (int(a),int(b))==divmod(j,32)
        q=math.sin((int(a)-int(b))*math.pi/32)**2
        error=max(error,abs(q-float(p)),abs(q-float(v)))
    assert error<1e-14
    model=sum(centers,[])
    source=(here/'mirror-score.zm').read_text(encoding='utf-8')
    predicted=[]
    batches=0
    with subprocess.Popen([exe,'bridge'],stdin=subprocess.PIPE,stdout=subprocess.PIPE) as proc:
        try:
            for start in range(0,len(X),64):
                sub=X[start:start+64]
                cmd=dict(action='run',source=source,vectors=[sum(sub,[]),model])
                proc.stdin.write((json.dumps(cmd)+'\n').encode())
                proc.stdin.flush()
                result=json.loads(proc.stdout.readline())
                if not result['ok']:raise ValueError(result['error'])
                y=list(map(int,result['output'].split()))
                assert len(y)==len(sub)
                predicted.extend(y)
                batches+=1
        finally:
            proc.stdin.close()
            assert proc.wait(timeout=30)==0
    squared=[i*i for i in range(17)]
    sine=[round(1e9*math.sin(i*math.pi/32)**2) for i in range(17)]
    assert predicted==[score(x,centers,sine) for x in X]
    baseline=[score(x,centers,squared) for x in X]
    ok=lambda y:sum(i==j for i,j in zip(labels,y))
    gain=sum(y==p and y!=b for y,p,b in zip(labels,predicted,baseline))
    loss=sum(y!=p and y==b for y,p,b in zip(labels,predicted,baseline))
    count=gain+loss
    pval=min(1,2*sum(math.comb(count,i) for i in range(min(gain,loss)+1))/(2**count))
    results=dict(executable=digest(exe),centers=digest(here/'8-centers.json'),dataset=digest(args.dataset),
        ordered_combinations=len(pairs),max_error=error,examples=len(X),batches=batches,pixel_comparisons=len(X)*5120,simulated_pairs=17*batches,
        table=sine,square_correct=ok(baseline),mirror_correct=ok(predicted),gains=gain,losses=loss,exact_p=pval,
        prediction_changes=sum(a!=b for a,b in zip(predicted,baseline)))
    out.mkdir(exist_ok=False)
    (out/'results.json').write_text(json.dumps(results,indent=2)+'\n')
    (out/'pairs.txt').write_text('\n'.join(pairs)+'\n')
    with (out/'predictions.csv').open('w',newline='') as f:
        w=csv.writer(f)
        w.writerow(['index','digit','squared','mirror'])
        w.writerows(zip(range(len(labels)),labels,baseline,predicted))
    print(json.dumps(results))
if __name__=='__main__':main()
