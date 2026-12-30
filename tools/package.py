"""Build portable binaries and archives. Run after tests. Requires Python 3.11+ and Go 1.24+."""
import gzip,hashlib,os,shutil,subprocess,tarfile,zipfile,sys
from pathlib import Path
base=Path(__file__).resolve().parents[1]
os.chdir(base)
out=base/'dist'/'release'
out.mkdir(parents=True,exist_ok=True)
version='0.1.17'
subprocess.run([sys.executable,'tools/vsix.py'],check=True)
extension=out/f'zmath-code-{version}.vsix'
shutil.copyfile(base/'dist'/extension.name,extension)
artifacts=[extension]
def portable_order(paths):
    # Path comparisons are case-insensitive on Windows. Sort the original
    # components as strings so every host writes the same archive order.
    return sorted(paths, key=lambda p: p.relative_to(base).parts)

for system in ['windows','linux','darwin']:
    for arch in ['amd64','arm64']:
        label=f'zmath-{version}-{system}-{arch}'
        work=base/'build'/label
        work.mkdir(parents=True,exist_ok=True)
        exe=work/('zmath.exe' if system=='windows' else 'zmath')
        subprocess.run(['go','build','-trimpath','-buildvcs=false','-ldflags=-s -w','-o',exe,'.'],
                       env=dict(os.environ,GOOS=system,GOARCH=arch,CGO_ENABLED='0'),check=True)
        runner=work/('zmath-run.exe' if system=='windows' else 'zmath-run')
        # Windows x64 ships just the main CLI while the 0.1.6 runner
        # detection is unresolved. Never package stale build outputs.
        files=[exe]
        with_runner=(system,arch)!=('windows','amd64')
        if with_runner:
            subprocess.run(['go','build','-tags','zmath_runner','-trimpath','-buildvcs=false','-ldflags=-s -w','-o',runner,'.'],
                           env=dict(os.environ,GOOS=system,GOARCH=arch,CGO_ENABLED='0'),check=True)
            files.append(runner)
        for name in ['NOTICE','LICENSE','LICENSE-GO','LICENSE-SYS','LICENSE-TERM','README.md','PRIVACY.md','AGENTS.md']:
            files.append(base/name)
        for folder in ['examples','bindings','docs','data']:
            files.extend(portable_order(x for x in (base/folder).rglob('*') if x.suffix in ('.zm','.md','.py','.csv','.mjs','.mts','.c','.h')))
        creative=base/'examples/creative'
        files.extend(portable_order(x for x in creative.glob('*/*') if x.suffix in ('.html','.js','.css','.json')))
        # Include the local package descriptors alongside their ZMath sources.
        files.extend(portable_order((base/'examples').glob('*/zmath.json')))
        files.extend([base/'docs/mirrors.html',base/'docs/raster.png',base/'docs/aster.png',base/'models/digit.zm',base/'models/optdigits.v14'])
        files.extend(portable_order((base/'circuits').glob('*.zq')))
        items=[(p,str(Path(label)/(p.name if p in (exe,runner) else p.relative_to(base))).replace('\\','/')) for p in files]
        if system=='windows':
            result=out/(label+'.zip')
            # Avoid leaking local checkout times or platform modes into the release.
            with zipfile.ZipFile(result,'w') as archive:
                for path,name in items:
                    info=zipfile.ZipInfo(name)
                    info.create_system=3
                    info.external_attr=(0o100755 if path in (exe,runner) else 0o100644)<<16
                    archive.writestr(info,path.read_bytes(),compress_type=zipfile.ZIP_DEFLATED,compresslevel=8)
            with zipfile.ZipFile(result) as a:
                assert a.testzip() is None
                assert set(a.namelist())=={n for _,n in items}
                assert all(a.read(n)==p.read_bytes() for p,n in items)
                binaries={n for n in a.namelist() if n.lower().endswith('.exe')}
                expected={label+'/zmath.exe'}
                if with_runner: expected.add(label+'/zmath-run.exe')
                if binaries!=expected: raise RuntimeError('Unexpected Windows executables')
        else:
            result=out/(label+'.tar.gz')
            with (result.open('wb') as output,
                  gzip.GzipFile(filename='',fileobj=output,mode='wb',mtime=0) as stream,
                  tarfile.open(fileobj=stream,mode='w') as archive):
                for path,name in items:
                    info=archive.gettarinfo(str(path),arcname=name)
                    info.mtime=0
                    info.uid=info.gid=0
                    info.uname=info.gname=''
                    info.mode=0o755 if path in (exe,runner) else 0o644
                    with open(path,'rb') as file:archive.addfile(info,file)
            with tarfile.open(result) as a:
                assert a.getnames()==[n for _,n in items]
                assert all(a.extractfile(n).read()==p.read_bytes() for p,n in items)
                assert all(a.getmember(n).mode==0o755 for p,n in items[:2])
        print(result.name,result.stat().st_size,flush=True)
        artifacts.append(result)
with open(out/'SHA256SUMS.txt','w',encoding='ascii',newline='\n') as f:
    for file in artifacts:f.write(hashlib.sha256(file.read_bytes()).hexdigest()+'  '+file.name+'\n')
