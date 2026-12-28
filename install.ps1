# ZMath Code v0.1.14. User-level, no admin. Verify the release archive before extracting.
param([string]$ArchiveDir='', [string]$Destination='', [switch]$NoPath)
$ErrorActionPreference='Stop'
$version='0.1.14'
$cpu=$env:PROCESSOR_ARCHITECTURE
if ($env:PROCESSOR_ARCHITEW6432) { $cpu=$env:PROCESSOR_ARCHITEW6432 }
if($cpu -notin @('AMD64','ARM64')){throw 'Windows x64 or ARM64 is required.'}
$label="zmath-$version-windows-$($cpu.ToLowerInvariant())"
$filename=$label+'.zip'
$url="https://github.com/ResearchForumOnline/ZMath-Code/releases/download/v$version"
if(!$Destination){$Destination=Join-Path $env:LOCALAPPDATA "Programs\ZMathCode\$version"}
$temp=Join-Path ([IO.Path]::GetTempPath()) ('zmath-'+[guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $temp | Out-Null
try {
    foreach($name in @($filename,'SHA256SUMS.txt')){
        if($ArchiveDir){Copy-Item -LiteralPath (Join-Path $ArchiveDir $name) -Destination (Join-Path $temp $name)}
        else{Invoke-WebRequest -UseBasicParsing -Uri "$url/$name" -OutFile (Join-Path $temp $name)}
    }
    $zip=Join-Path $temp $filename
    $digest=(Get-FileHash -Algorithm SHA256 -LiteralPath $zip).Hash.ToLowerInvariant()
    if((Get-Content -LiteralPath (Join-Path $temp 'SHA256SUMS.txt')) -cnotcontains "$digest  $filename"){throw 'Checksum mismatch. No installation.'}
    Expand-Archive -LiteralPath $zip -DestinationPath $temp
    $from=Join-Path $temp $label
    $target=Join-Path $Destination 'zmath.exe'
    $runner=Join-Path $Destination 'zmath-run.exe'
    $sourceRunner=Join-Path $from 'zmath-run.exe'
    $withRunner=$cpu -eq 'ARM64'
    if(!(Test-Path -LiteralPath (Join-Path $from 'zmath.exe') -PathType Leaf)){throw 'Missing compiler'}
    if($withRunner -and !(Test-Path -LiteralPath $sourceRunner -PathType Leaf)){throw 'Missing ARM64 runner'}
    if(!$withRunner -and (Test-Path -LiteralPath $sourceRunner)){throw 'Unexpected x64 runner'}
    if(Test-Path -LiteralPath $Destination){
        if(!$withRunner -and (Test-Path -LiteralPath $runner)){throw 'Choose a fresh destination without an old runner.'}
        if($withRunner -and (!(Test-Path -LiteralPath $runner) -or (Get-FileHash -LiteralPath $runner).Hash -ne (Get-FileHash -LiteralPath $sourceRunner).Hash)){throw 'Destination already contains a different installation.'}
        if(!(Test-Path -LiteralPath $target) -or (Get-FileHash -LiteralPath $target).Hash -ne (Get-FileHash -LiteralPath (Join-Path $from 'zmath.exe')).Hash){throw 'Destination exists. Pick an unused -Destination.'}
    }else{
        New-Item -ItemType Directory -Path $Destination -Force|Out-Null
        Copy-Item -Path (Join-Path $from '*') -Destination $Destination -Recurse
    }
    if(!$NoPath){
        $current=[Environment]::GetEnvironmentVariable('Path','User')
        if(($current -split ';') -notcontains $Destination){[Environment]::SetEnvironmentVariable('Path',("$Destination;"+$current),'User')}
        $env:Path="$Destination;"+$env:Path
    }
    if($withRunner){
        & $runner --version
        if($LASTEXITCODE -ne 0){throw 'Offline runner startup failed.'}
    }else{
        Write-Host 'On Windows x64 use zmath run main.zm for local programs.'
    }
    & $target version
    if($LASTEXITCODE -ne 0){throw 'Startup test failed.'}
    Write-Host ('Ready. Run zmath studio, or open '+$target)
} finally {
    $root=[IO.Path]::GetFullPath([IO.Path]::GetTempPath()).TrimEnd('\')+'\'
    $where=[IO.Path]::GetFullPath($temp)
    if($where.StartsWith($root,[StringComparison]::OrdinalIgnoreCase) -and ([IO.Path]::GetFileName($where) -match '^zmath-[0-9a-f-]{36}$')){
        Remove-Item -LiteralPath $where -Recurse -Force
    }
}
