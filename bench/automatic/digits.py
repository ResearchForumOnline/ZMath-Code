"""Optdigits classifier. Train on the train file only. Inference runs as .zm.
Dataset by Alpaydin and Kaynak (1998), UCI, CC BY 4.0. DOI 10.24432/C50P49.
Inputs are centered and integer cluster centers are derived from training data.
"""
import io,json,sys,hashlib,zipfile,subprocess,random,statistics as st,csv,time,platform
from pathlib import Path
import numpy as np
ROOT=Path(__file__).resolve().parents[2]
URL="https://archive.ics.uci.edu/static/public/80/optical+recognition+of+handwritten+digits.zip"
HASH="0d7b054fea010270e9b3f06411c654c5e59547732ad626381980baffe0a23fb0"
def train(xs,ys,k):
    # Deterministic, integer Lloyd iterations. Keep empty centers fixed.
    rng=np.random.default_rng(7301)
    groups=[]
    for label in range(10):
        rows=xs[ys==label]
        c=rows[rng.choice(len(rows),size=k,replace=False)].copy()
        for _ in range(20):
            sq=((rows[:,None,:]-c[None,:,:])**2).sum(axis=2)
            idx=sq.argmin(axis=1)
            for j in range(k):
                cluster=rows[idx==j]
                if len(cluster):c[j]=np.rint(cluster.mean(axis=0)).astype(np.int64)
        groups.append(c)
    return np.stack(groups,axis=1).reshape(-1,64)
def source(mode):
    op='zdot' if mode=='v14' else 'dot'
    s=['# Nearest centers in signed integer space. Inputs are centered at eight.',
       '# Inputs contain no test labels. Lower digit wins an exact tie.',
       'fn main(images:vec, model:vec, biases:vec) -> i64:',
       '    let count = len(images)/64','    assert(len(images) == 64*count)',
       '    assert(len(model) == 64*len(biases))','    let blocks = len(biases)/10',
       '    assert((blocks>0) & (len(biases) == blocks*10))',
       '    let input = zeros(64)','    let top = zeros(count)','    let label = zeros(count)']
    for j in range(10):s.append(f'    let w{j} = zeros(64)')
    s.extend(['    for n in range(count):','        top[n] = -1000000',
              '    for block in range(blocks):','        let base = block*640','        for i in range(64):'])
    for j in range(10):s.append(f'            w{j}[i] = model[base+{64*j}+i]')
    s.extend(['        for n in range(count):','            for i in range(64):',
              '                input[i] = images[n*64+i]'])
    for j in range(10):
        s.extend([f'            let s{j} = 2*{op}(input,w{j})-biases[block*10+{j}]',
                  f'            if (s{j} > top[n]) | ((s{j} == top[n]) & ({j} < label[n])):',
                  f'                top[n] = s{j}',f'                label[n] = {j}'])
    s.extend(['    for n in range(count):','        print(label[n])','    return count'])
    return '\n'.join(s)+'\n'
def one(p,blob):
    start=time.perf_counter_ns()
    p.stdin.write(blob);p.stdin.flush()
    answer=p.stdout.readline()
    duration=(time.perf_counter_ns()-start)/1e6
    parsed=json.loads(answer)
    if not parsed.get('ok'):raise RuntimeError(parsed.get('error'))
    return duration,np.array([int(x) for x in parsed['output'].split()])
def main(executable,dataset,out,trials):
    exe=Path(executable).resolve(strict=True)
    path=Path(dataset).resolve(strict=True)
    assert hashlib.sha256(path.read_bytes()).hexdigest()==HASH
    out=Path(out)
    out.mkdir(exist_ok=False,parents=True)
    with zipfile.ZipFile(path) as f:
        train_file=np.loadtxt(io.BytesIO(f.read('optdigits.tra')),delimiter=',',dtype=np.int64)
        assert train_file.shape==(3823,65)
        models={str(k):train(train_file[:,:64]-8,train_file[:,64],k) for k in (1,8)}
        test=np.loadtxt(io.BytesIO(f.read('optdigits.tes')),delimiter=',',dtype=np.int64)
    assert test.shape==(1797,65)
    x=test[:,:64]-8
    assert x.min()>=-8 and x.max()<=8
    labels=test[:,64]
    table=np.zeros(32,dtype=np.int64)
    with (ROOT/'data/vocabulary.csv').open(encoding='utf-8-sig') as f:
        for row in csv.DictReader(f):table[int(row['decimal'])]=int(row['V14'],2)
    assert len(set(table))==32
    rng=random.Random(424411)
    summary=dict(sha256=HASH,exe=hashlib.sha256(exe.read_bytes()).hexdigest(),platform=platform.platform(),train=3823,test=1797,trials=trials,source=URL)
    p=subprocess.Popen([exe,'bridge'],stdin=subprocess.PIPE,stdout=subprocess.PIPE)
    predictions=[]
    try:
        for name,c in models.items():
            k=int(name)
            assert c.min()>=-8 and c.max()<=8
            biases=(c*c).sum(axis=1)
            dist=((x[:,None,:]-c[None,:,:])**2).sum(axis=2)
            expected=dist.reshape(-1,k,10).min(axis=1).argmin(axis=1)
            model_words=table[c.ravel()&31]
            bits=''.join(f'{word:014b}' for word in model_words)
            assert len(bits)%8==0
            packed=int(bits,2).to_bytes(len(bits)//8,'big')
            (out/(name+'-centers.v14')).write_bytes(packed)
            if k==8 and (ROOT/'models/optdigits.v14').exists():
                assert packed==(ROOT/'models/optdigits.v14').read_bytes()
            blobs={}
            for mode in ['raw','v14']:
                def encode(a):return (a if mode=='raw' else table[a&31]).ravel().tolist()
                src=source(mode)
                (out/(mode+'.zm')).write_text(src)
                model=encode(c)
                blobs[mode]=(json.dumps(dict(action='run',source=src,vectors=[encode(x),model,biases.tolist()]),separators=(',',':'))+'\n').encode()
                assert len(blobs[mode])<2*1024*1024
            values=[]
            for rep in range(-1,trials):
                row={}
                for mode in rng.sample(list(blobs),2):
                    elapsed,result=one(p,blobs[mode])
                    assert np.array_equal(result,expected),(mode,rep,result.shape)
                    row[mode]=elapsed
                if rep>=0:values.append(row)
            score=int((expected==labels).sum())
            ratios=[r['raw']/r['v14'] for r in values]
            med={mode:st.median(r[mode] for r in values) for mode in blobs}
            summary[name]=dict(correct=score,accuracy=score/len(labels),products=len(x)*len(c)*64,coefficients=c.size,packed5_bytes=c.size*5//8,packed14_bytes=c.size*14//8,raw_int8_bytes=c.size,bias_bytes=8*len(biases),request_bytes={k:len(v) for k,v in blobs.items()},median_ms=med,paired_raw_over_v14=st.median(ratios),v14_wins=sum(r>1 for r in ratios),samples=values)
            predictions.append(expected)
            (out/(name+'-centers.json')).write_text(json.dumps(c.tolist()))
            print(name,score,len(labels),med,flush=True)
        with (out/'predictions.csv').open('w',newline='') as f:
            w=csv.writer(f)
            w.writerow(['index','label','one_center','eight_centers'])
            w.writerows(zip(range(len(labels)),labels,*predictions))
        (out/'digits.json').write_text(json.dumps(summary,indent=2))
    finally:
        p.stdin.close()
        if p.wait(timeout=15)!=0:raise RuntimeError('bridge exit')
if __name__=='__main__':main(sys.argv[1],sys.argv[2],sys.argv[3],int(sys.argv[4]) if len(sys.argv)>4 else 15)
