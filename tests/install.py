"""Test local package installs in disposable paths, without touching user settings."""
from pathlib import Path
import tempfile,sys,os,hashlib,subprocess as sp,tarfile,zipfile,platform
base=Path(__file__).resolve().parents[1]
system={'win32':'windows','linux':'linux','darwin':'darwin'}[sys.platform]
cpu={'amd64':'amd64','x86_64':'amd64','arm64':'arm64','aarch64':'arm64'}[platform.machine().lower()]
version=sp.check_output([os.environ['ZMATH'],'version'],text=True).split()[2]
major,minor,patch=version.split('.')
assert (major,minor)==('0','1') and patch.isdigit()
patch_version=int(patch)
assert f'version={version}\n' in (base/'install.sh').read_text()
assert "$version='"+version+"'" in (base/'install.ps1').read_text()
label=f'zmath-{version}-{system}-{cpu}'
windows=system=='windows'
with_runner=not (windows and cpu=='amd64')
with tempfile.TemporaryDirectory() as td:
    d=Path(td)
    target=d/'Test Install'
    ext='.exe' if windows else ''
    runner=d/('zmath-run'+ext)
    if with_runner:sp.run(['go','build','-trimpath','-buildvcs=false','-ldflags=-s -w','-tags','zmath_runner','-o',runner,'.'],cwd=base,check=True)
    run_name=label+'/zmath-run'+ext
    name=label+'/zmath'+ext
    path=d/(label+('.zip' if windows else '.tar.gz'))
    if windows:
        with zipfile.ZipFile(path,'w') as f:
            f.write(os.environ['ZMATH'],name)
            if with_runner:f.write(runner,run_name)
        cmd=['pwsh','-NoProfile','-File',base/'install.ps1','-NoPath','-ArchiveDir',d,'-Destination',target]
        exe=target/'zmath.exe'
    else:
        with tarfile.open(path,'w:gz') as f:
            f.add(os.environ['ZMATH'],arcname=name)
            f.add(runner,arcname=run_name)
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
    installed=exe.with_name('zmath-run'+ext)
    assert b'Correct 4 of 4' in sp.check_output([exe,'run',base/'examples/chip.zm'])
    if with_runner:
        assert installed.read_bytes()==runner.read_bytes()
        assert b'Correct 4 of 4' in sp.check_output([installed,base/'examples/chip.zm'])
    else:
        assert not installed.exists()
        # A non-executable marker models an old installation. Do not
        # overwrite it, start it, or accept it as part of the new package.
        installed.write_bytes(b'stale')
        assert sp.run(cmd,env=env,capture_output=True).returncode!=0
        assert installed.read_bytes()==b'stale'
        installed.unlink()
        with zipfile.ZipFile(path,'a') as f:f.writestr(run_name,b'unexpected')
        sums.write_text(hashlib.sha256(path.read_bytes()).hexdigest()+'  '+path.name+'\n')
        assert sp.run(cmd,env=env,capture_output=True).returncode!=0
        assert not installed.exists()
    if not windows:
        installed.unlink()
        installed.write_bytes(b'unrelated offline tool')
        for patch in range(patch_version):
            mine=target/f'share/zmath-code/0.1.{patch}/zmath'
            mine.parent.mkdir(parents=True)
            mine.write_bytes(b'original')
            exe.unlink()
            exe.symlink_to(mine)
            sp.run(cmd,env=env,check=True)
            assert exe.read_bytes()==Path(os.environ['ZMATH']).read_bytes()
            assert mine.read_bytes()==b'original'
        assert installed.read_bytes()==b'unrelated offline tool'
        # Do not redirect the link of a newer installation back to this release.
        newer=target/f'share/zmath-code/0.1.{patch_version+1}/zmath'
        newer.parent.mkdir(parents=True)
        newer.write_bytes(b'newer')
        exe.unlink()
        exe.symlink_to(newer)
        assert sp.run(cmd,env=env,capture_output=True).returncode!=0 and exe.read_bytes()==b'newer'
        for label in ('09', '1/extra', 'test', '1.0', '+1', '1/../0', '999999999999999999999999999999999999'):
            old=str(target/'share/zmath-code')+'/0.1.'+label+'/zmath'
            exe.unlink()
            exe.symlink_to(old)
            assert sp.run(cmd,env=env,capture_output=True).returncode!=0 and os.readlink(exe)==old
        exe.unlink()
        exe.write_bytes(b'unrelated')
        assert sp.run(cmd,env=env,capture_output=True).returncode!=0 and exe.read_bytes()==b'unrelated'
    print('Installer verified on',system,cpu)
