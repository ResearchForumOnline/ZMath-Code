"""Build portable binaries and archives. Run after tests. Requires Python 3.11+ and Go 1.24+."""
import hashlib,os,shutil,subprocess,tarfile,zipfile,sys
from pathlib import Path
base=Path(__file__).resolve().parents[1]
os.chdir(base)
out=base/'dist'/'release'
out.mkdir(parents=True,exist_ok=True)
version='0.1.5'
subprocess.run([sys.executable,'tools/vsix.py'],check=True)
extension=out/f'zmath-code-{version}.vsix'
shutil.copyfile(base/'dist'/extension.name,extension)
artifacts=[extension]
for system in ['windows','linux','darwin']:
    for arch in ['amd64','arm64']:
        label=f'zmath-{version}-{system}-{arch}'
        work=base/'build'/label
        work.mkdir(parents=True,exist_ok=True)
        exe=work/('zmath.exe' if system=='windows' else 'zmath')
        subprocess.run(['go','build','-trimpath','-buildvcs=false','-ldflags=-s -w','-o',exe,'.'],
                       env=dict(os.environ,GOOS=system,GOARCH=arch,CGO_ENABLED='0'),check=True)
        files=[exe]
        for name in ['NOTICE','LICENSE','LICENSE-GO','LICENSE-SYS','LICENSE-TERM','README.md','PRIVACY.md','AGENTS.md']:
            files.append(base/name)
        for folder in ['examples','bindings','docs','data']:
            files.extend(sorted(x for x in (base/folder).rglob('*') if x.suffix in ('.zm','.md','.py','.csv','.mjs','.mts','.c')))
        files.extend([base/'examples/ramps/zmath.json',base/'docs/mirrors.html'])
        items=[(p,str(Path(label)/(p.name if p==exe else p.relative_to(base))).replace('\\','/')) for p in files]
        if system=='windows':
            result=out/(label+'.zip')
            with zipfile.ZipFile(result,'w',compression=zipfile.ZIP_DEFLATED,compresslevel=8) as archive:
                for path,name in items:archive.write(path,name)
            with zipfile.ZipFile(result) as a:assert a.testzip() is None and a.read(items[0][1])==exe.read_bytes()
        else:
            result=out/(label+'.tar.gz')
            with tarfile.open(result,'w:gz') as archive:
                for path,name in items:
                    info=archive.gettarinfo(str(path),arcname=name)
                    info.uid=info.gid=0
                    info.uname=info.gname=''
                    info.mode=0o755 if path==exe else 0o644
                    with open(path,'rb') as file:archive.addfile(info,file)
            with tarfile.open(result) as a:
                assert a.extractfile(items[0][1]).read()==exe.read_bytes()
                assert a.getmember(items[0][1]).mode==0o755
        print(result.name,result.stat().st_size,flush=True)
        artifacts.append(result)
with open(out/'SHA256SUMS.txt','w',encoding='ascii',newline='\n') as f:
    for file in artifacts:f.write(hashlib.sha256(file.read_bytes()).hexdigest()+'  '+file.name+'\n')
