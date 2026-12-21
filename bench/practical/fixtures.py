"""Frozen public input bytes for the practical benchmark. See SOURCES.md."""
from pathlib import Path
from hashlib import sha256
import io, json, zipfile, subprocess, sys, array

HERE = Path(__file__).resolve().parent
OUT = HERE.parents[1]/'build'/'practical'
OUT.mkdir(parents=True, exist_ok=True)
ROOT = 'https://7851b30b.talktoai-org.pages.dev/'
CSV = 'https://raw.githubusercontent.com/ResearchForumOnline/research/577c79ff9b75ea83fbb66902dcbe429a6fd46299/papers/cycle-memory-1.0/results/clock.csv'
POWER = 'https://archive.ics.uci.edu/static/public/235/individual+household+electric+power+consumption.zip'
RELEASES = 'https://github.com/ResearchForumOnline/ZMath-Code/releases/download/'
EXE = ['9a658ec15b999f607d137e25b9b9c21f71041a05cce81c646ee6892a76f07943',
       'a3ead694b0dc0671d19f24e45117c4ef6aa02f04c1b3700c3d657a7042b435e2']
PAGES = ['spectramind-q/', 'zba/', 'research/', 'research/spectramind-q-recursive-labels/',
         'spectramind-q/blind/', '', 'talktoai-code/', 'zmath-code/', 'research/zba-exchanged-anchors/',
         'research/quantum-seal-v/', 'about/', 'directory/', 'research/zmath-code/',
         'research/tuna9-transfer/explore/']

def fetch(url, name, digest=None):
    dest = OUT/name
    if not dest.exists():
        subprocess.run(['curl','-fsSL','--retry','3','--max-time','120',url,'-o',str(dest)],check=True)
    data = dest.read_bytes()
    if digest and sha256(data).hexdigest()!=digest:
        raise ValueError(name)
    return data

def programs():
    for i, digest in enumerate(EXE,1):
        name=f'zmath-0.1.{i}-windows-amd64'
        src=fetch(f'{RELEASES}v0.1.{i}/{name}.zip',name+'.zip',digest)
        with zipfile.ZipFile(io.BytesIO(src)) as z:
            yield f'v{i}.bin', z.read(name+'/zmath.exe')

def rebuild(local):
    from PIL import Image
    def page(path, name):
        return (local/'site012'/'staged'/path).read_bytes() if local else fetch(ROOT+path.removesuffix('index.html'),name)
    pages=[page(p+'index.html',f'page{i}.html') for i,p in enumerate(PAGES)]
    csv=(local/'research012'/'papers'/'cycle-memory-1.0'/'results'/'clock.csv').read_bytes() if local else fetch(CSV,'clock-source.csv')
    img=page('assets/zba-atlas.png','atlas.png')
    blue=Image.open(io.BytesIO(img)).getchannel('B')
    assert blue.size==(1200,630)
    watts=array.array('H')
    src=fetch(POWER,'power.zip','9f84b46ade8a2d8e1286ec4b2b6c2987a45a755c59f263be3b3b3d10dfbda3ff')
    with zipfile.ZipFile(io.BytesIO(src)) as z, z.open('household_power_consumption.txt') as f:
        next(f)
        for line in f:
            kw=line.split(b';',3)[2]
            if kw in (b'?',b''):
                watts.append(65535)
            else:
                whole,_,frac=kw.partition(b'.')
                assert len(frac)<=3
                w=int(whole)*1000+int(frac.ljust(3,b'0'))
                assert 0<=w<65535
                watts.append(w)
    assert len(watts)==2075259 and watts.itemsize==2
    if sys.byteorder!='little':
        watts.byteswap()
    return {'pages.bin':b'\n'.join(pages),'clock.csv':csv.replace(b'\r\n',b'\n'),
            'blue.bin':blue.tobytes(),'watts.bin':watts.tobytes()}

def prepare(mode='',local=None):
    path=HERE/'inputs.zip'
    if mode=='--freeze':
        data=rebuild(local)
        with zipfile.ZipFile(path,'x') as z:
            for name,raw in data.items():
                z.writestr(zipfile.ZipInfo(name),raw,compress_type=zipfile.ZIP_DEFLATED,compresslevel=9)
    elif mode=='--rebuild':
        data=rebuild(local)
    else:
        with zipfile.ZipFile(path) as z:
            data={k:z.read(k) for k in ('pages.bin','clock.csv','blue.bin','watts.bin')}
    data.update(programs())
    manifest={k:dict(size=len(v),sha256=sha256(v).hexdigest()) for k,v in data.items()}
    target=HERE/'inputs.json'
    if mode=='--freeze':
        target.write_text(json.dumps(manifest,indent=2)+'\n')
    if json.loads(target.read_text())!=manifest:
        raise ValueError('Input snapshot changed')
    for k,v in data.items():
        (OUT/k).write_bytes(v)
    return manifest

if __name__=='__main__':
    print(prepare(sys.argv[1] if len(sys.argv)>1 else '',Path(sys.argv[2]) if len(sys.argv)>2 else None))
