"""Four fixed ZMath classifiers on UCI Optdigits. Separate from scored compiler tests.
Alpaydin & Kaynak, 1998. https://doi.org/10.24432/C50P49, CC BY 4.0.
"""
import csv,hashlib,subprocess as sp,sys,json,os,platform,urllib.request,time
from pathlib import Path as P
workspace=P(__file__).resolve().parents[2]
root=workspace/'development-compiler'
out=root/'build'/'automatic'
out.mkdir(exist_ok=False,parents=True)
rev=sp.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
lab=sp.check_output(['git','rev-parse','HEAD'],cwd=workspace,text=True).strip()
def run(*args):
    sp.run(args,cwd=root,timeout=330,check=True)
exe=root/'build'/('now.exe' if os.name=='nt' else 'now')
run('go','build','-buildvcs=false','-trimpath','-ldflags=-s -w','-o',exe,'.')
source=root/'build'/'generated.c'
run(exe,'emit-bytes',root/'bench/general/task.zm','-o',source)
emitted=hashlib.sha256(source.read_bytes()).hexdigest()
assert emitted=='fbdf90344137e863ca0b0664c7b48c9869712591d0a30c6a63dc0a6b4be127f9'
url='https://archive.ics.uci.edu/static/public/80/optical+recognition+of+handwritten+digits.zip'
path=out/'digits.zip'
for attempt in range(3):
    try:
        with urllib.request.urlopen(url,timeout=35) as response:
            data=response.read(4000000)
        assert hashlib.sha256(data).hexdigest()=='0d7b054fea010270e9b3f06411c654c5e59547732ad626381980baffe0a23fb0'
        path.write_bytes(data)
        break
    except OSError:
        if attempt==2: raise
        time.sleep(10)
with (root/'data/vocabulary.csv').open(encoding='utf-8-sig') as f:
    vocab={r['V14']:(int(r['decimal'])+16)%32-16 for r in csv.DictReader(f)}
bits=''.join(f'{v:08b}' for v in (root/'models/optdigits.v14').read_bytes())
assert len(bits)==14*5120
weights=[vocab[bits[i:i+14]] for i in range(0,len(bits),14)]
directory=P(__file__).resolve().parent/'pixels'
(directory/'8-centers.json').write_text(json.dumps([weights[i:i+64] for i in range(0,5120,64)]))
run(sys.executable,'-B',directory/'compare_four.py',path,out/'host-pixels.json',exe)
(out/'host.json').write_text(json.dumps(dict(os=platform.system(),arch=platform.machine(),commit=lab,head=rev,emitted=emitted)))
