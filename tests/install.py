"""Test local package installs in disposable paths, without touching user settings."""
from pathlib import Path
import tempfile,sys,os,hashlib,subprocess as sp,tarfile,zipfile,platform
base=Path(__file__).resolve().parents[1]
system={'win32':'windows','linux':'linux','darwin':'darwin'}[sys.platform]
cpu={'amd64':'amd64','x86_64':'amd64','arm64':'arm64','aarch64':'arm64'}[platform.machine().lower()]
patch_version=5
label=f'zmath-0.1.{patch_version}-{system}-{cpu}'
windows=system=='windows'
with tempfile.TemporaryDirectory() as td:
    d=Path(td)
    target=d/'Test Install'
    ext='.exe' if windows else ''
    name=label+'/zmath'+ext
    path=d/(label+('.zip' if windows else '.tar.gz'))
    if windows:
        with zipfile.ZipFile(path,'w') as f:f.write(os.environ['ZMATH'],name)
        cmd=['pwsh','-NoProfile','-File',base/'install.ps1','-NoPath','-ArchiveDir',d,'-Destination',target]
        exe=target/'zmath.exe'
    else:
        with tarfile.open(path,'w:gz') as f:f.add(os.environ['ZMATH'],arcname=name)
        cmd=['sh',base/'install.sh']
        exe=target/'bin/zmath'
    sums=d/'SHA256SUMS.txt'
    env=dict(os.environ,ZMATH_PREFIX=str(target),ZMATH_ARCHIVE_DIR=str(d))
    sums.write_text('0'*64+'  '+path.name+'\n')
    assert sp.run(cmd,env=env,capture_output=True).returncode!=0 and not exe.exists()
    sums.write_text(hashlib.sha256(path.read_bytes()).hexdigest()+'  '+path.name+'\n')
    for _ in range(2):sp.run(cmd,env=env,check=True)
    assert b'Correct 4 of 4' in sp.check_output([exe,'demo'])
    assert exe.read_bytes()==Path(os.environ['ZMATH']).read_bytes()
    if not windows:
        for patch in range(patch_version):
            mine=target/f'share/zmath-code/0.1.{patch}/zmath'
            mine.parent.mkdir(parents=True)
            mine.write_bytes(b'original')
            exe.unlink()
            exe.symlink_to(mine)
            sp.run(cmd,env=env,check=True)
            assert exe.read_bytes()==Path(os.environ['ZMATH']).read_bytes()
            assert mine.read_bytes()==b'original'
        # Do not redirect the link of a newer installation back to this release.
        newer=target/f'share/zmath-code/0.1.{patch_version+1}/zmath'
        newer.parent.mkdir(parents=True)
        newer.write_bytes(b'newer')
        exe.unlink()
        exe.symlink_to(newer)
        assert sp.run(cmd,env=env,capture_output=True).returncode!=0 and exe.read_bytes()==b'newer'
        exe.unlink()
        exe.write_bytes(b'unrelated')
        assert sp.run(cmd,env=env,capture_output=True).returncode!=0 and exe.read_bytes()==b'unrelated'
    print('Installer verified on',system,cpu)
