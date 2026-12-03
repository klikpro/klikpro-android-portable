# Klikpro Android Portable - download official SDK components into this folder.
# No Android Studio, no LDPlayer, no global Java installation.
[CmdletBinding()]
param([switch]$BootstrapOnly)
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
$root = $PSScriptRoot
$sdk = Join-Path $root 'Engine\SDK'
$jdk = Join-Path $root 'Engine\JDK'
$avdHome = Join-Path $root 'Data\avd'
$androidHome = Join-Path $root 'Data\android-home'
$logs = Join-Path $root 'Logs'
$avd = 'Klikpro_API34'
$image = 'system-images;android-34;google_apis;x86_64'
$toolsUrl = 'https://dl.google.com/android/repository/commandlinetools-win-15859902_latest.zip'
$toolsHash = '90ae805d20434428bffcb699c290860f19bb5f66a67e6b330067e3de801fb04a'
$jdkApi = 'https://api.adoptium.net/v3/assets/latest/21/hotspot?architecture=x64&image_type=jdk&os=windows&vendor=eclipse'
$stage = 'initialization'
$work = Join-Path $root 'Engine\.setup-temp'
$failed = $false
$transcript = $false

function Require-Success([string]$stage) {
    if ($LASTEXITCODE -ne 0) { throw "$stage failed (exit $LASTEXITCODE)." }
}
# Use one release metadata response for the archive URL and its exact SHA256.
function Get-TemurinPackage {
    $last = ''
    for ($attempt = 1; $attempt -le 3; $attempt++) {
        try {
            $releases = @(Invoke-RestMethod -Uri $jdkApi -Method Get -TimeoutSec 60 -Headers @{'Accept'='application/json'})
            $matches = @($releases | Where-Object {
                $_.binary.architecture -eq 'x64' -and $_.binary.os -eq 'windows' -and
                $_.binary.image_type -eq 'jdk' -and $_.binary.jvm_impl -eq 'hotspot' -and
                $_.binary.package.name -match '^OpenJDK21U-jdk_x64_windows_hotspot_.+\.zip$'
            })
            if ($matches.Count -eq 0) { throw 'No Windows x64 Temurin JDK 21 ZIP in official metadata.' }
            $pkg = $matches[0].binary.package
            $url = [string]$pkg.link
            $hash = ([string]$pkg.checksum).Trim()
            if ($url -notmatch '^https://github\.com/adoptium/temurin21-binaries/releases/download/[^?#]+\.zip$') {
                throw 'Unexpected Temurin archive URL.'
            }
            if ($hash -notmatch '\A[a-fA-F0-9]{64}\z') { throw 'Official Temurin metadata has no valid SHA256.' }
            Write-Host "Resolved Temurin JDK: $($pkg.name)"
            return [pscustomobject]@{ Url = $url; Hash = $hash; Name = [string]$pkg.name }
        } catch {
            $last = $_.Exception.Message
            Write-Host "JDK metadata attempt $attempt/3: $last" -ForegroundColor Yellow
            if ($attempt -lt 3) { Start-Sleep -Seconds ($attempt * 2) }
        }
    }
    throw "Cannot read verified JDK metadata from Adoptium: $last"
}
function Get-VerifiedArchive([string]$url, [string]$dest, [string]$hash) {
    $hash = $hash.Trim()
    if ($hash -notmatch '\A[a-fA-F0-9]{64}\z') { throw "Invalid published SHA256 for $url." }
    if (Test-Path -LiteralPath $dest) {
        if ((Get-FileHash -LiteralPath $dest -Algorithm SHA256).Hash -eq $hash) {
            Write-Host "Reusing verified archive: $(Split-Path $dest -Leaf)"
            return
        }
        Remove-Item -LiteralPath $dest -Force
    }
    $partial = "$dest.partial"
    $last = ''
    for ($attempt = 1; $attempt -le 3; $attempt++) {
        try {
            if (Test-Path -LiteralPath $partial) { Remove-Item -LiteralPath $partial -Force }
            Write-Host "Downloading ($attempt/3): $url"
            Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile $partial -TimeoutSec 900
            $actual = (Get-FileHash -LiteralPath $partial -Algorithm SHA256).Hash
            if ($actual -ne $hash) { throw "SHA256 mismatch. Expected $hash; got $actual. Archive will not be executed." }
            Move-Item -LiteralPath $partial -Destination $dest -Force
            Write-Host "SHA256 verified: $(Split-Path $dest -Leaf)"
            return
        } catch {
            $last = $_.Exception.Message
            if (Test-Path -LiteralPath $partial) { Remove-Item -LiteralPath $partial -Force }
            Write-Host "Download attempt $attempt/3 failed: $last" -ForegroundColor Yellow
            if ($attempt -lt 3) { Start-Sleep -Seconds ($attempt * 2) }
        }
    }
    throw "Download/verification failed for $url : $last"
}

try {
    foreach ($dir in @($sdk,$avdHome,$androidHome,$logs,$work)) {
        New-Item -ItemType Directory -Path $dir -Force | Out-Null
    }
    $errorFile = Join-Path $logs 'setup-error.txt'
    if (Test-Path -LiteralPath $errorFile) { Remove-Item -LiteralPath $errorFile -Force }
    Start-Transcript -Path (Join-Path $logs 'setup-android.txt') -Append | Out-Null
    $transcript = $true
    if (-not [Environment]::Is64BitOperatingSystem) { throw 'Windows x64 required.' }
    $drive = Get-Item -LiteralPath $root
    $requiredFree = if ($BootstrapOnly) { 2GB } else { 15GB }
    if ($drive.PSDrive.Free -lt $requiredFree) { throw 'Not enough free disk space for setup.' }
    Write-Host 'Klikpro Android Portable v0.2.2 | Setup Android 14' -ForegroundColor Cyan
    Write-Host 'Official Google SDK packages and Eclipse Temurin OpenJDK 21 are downloaded to Engine.'
    Write-Host 'No permanent Windows changes are made by this script.'
    Write-Host 'Review and accept the Android SDK licenses yourself when prompted.'
    $stage = 'Java 21 bootstrap'
    $java = Join-Path $jdk 'bin\java.exe'
    if (-not (Test-Path -LiteralPath $java)) {
        $pkg = Get-TemurinPackage
        $archive = Join-Path $work 'jdk.zip'
        Get-VerifiedArchive $pkg.Url $archive $pkg.Hash
        $extract = Join-Path $work 'jdk-unpack'
        if (Test-Path -LiteralPath $extract) { Remove-Item -LiteralPath $extract -Recurse -Force }
        Expand-Archive -LiteralPath $archive -DestinationPath $extract
        $dir = @(Get-ChildItem -LiteralPath $extract -Directory | Where-Object { Test-Path -LiteralPath (Join-Path $_.FullName 'bin\java.exe') })
        if ($dir.Count -ne 1) { throw 'Unexpected JDK archive structure.' }
        if (Test-Path -LiteralPath $jdk) { Remove-Item -LiteralPath $jdk -Recurse -Force }
        Move-Item -LiteralPath $dir[0].FullName -Destination $jdk
        Remove-Item -LiteralPath $archive -Force
        Remove-Item -LiteralPath $extract -Recurse -Force
    }
    $stage = 'Google command-line tools bootstrap'
    $latest = Join-Path $sdk 'cmdline-tools\latest'
    $manager = Join-Path $latest 'bin\sdkmanager.bat'
    $avdManager = Join-Path $latest 'bin\avdmanager.bat'
    if (!(Test-Path -LiteralPath $manager) -or !(Test-Path -LiteralPath $avdManager)) {
        $archive = Join-Path $work 'cmdline-tools.zip'
        Get-VerifiedArchive $toolsUrl $archive $toolsHash
        $extract = Join-Path $work 'tools-unpack'
        if (Test-Path -LiteralPath $extract) { Remove-Item -LiteralPath $extract -Recurse -Force }
        Expand-Archive -LiteralPath $archive -DestinationPath $extract
        if (!(Test-Path -LiteralPath (Join-Path $extract 'cmdline-tools\bin\sdkmanager.bat'))) { throw 'Unexpected SDK archive structure.' }
        New-Item -ItemType Directory -Path (Split-Path $latest) -Force | Out-Null
        if (Test-Path -LiteralPath $latest) { Remove-Item -LiteralPath $latest -Recurse -Force }
        Move-Item -LiteralPath (Join-Path $extract 'cmdline-tools') -Destination $latest
        Remove-Item -LiteralPath $archive -Force
        Remove-Item -LiteralPath $extract -Recurse -Force
    }
    $env:JAVA_HOME = $jdk
    $env:ANDROID_HOME = $sdk
    $env:ANDROID_SDK_ROOT = $sdk
    $env:ANDROID_AVD_HOME = $avdHome
    $env:ANDROID_USER_HOME = $androidHome
    $env:ANDROID_EMULATOR_HOME = $androidHome
    $env:ANDROID_SDK_HOME = (Join-Path $root 'Data')
    $env:Path = "$jdk\bin;$env:Path"
    $stage = 'SDK manager Java compatibility'
    & $manager "--sdk_root=$sdk" --version
    Require-Success 'SDK manager version'
    if ($BootstrapOnly) {
        Write-Host 'BOOTSTRAP VERIFIED: official JDK and command-line tools downloaded, SHA256 checked, extracted, SDK manager executed.' -ForegroundColor Green
        exit 0
    }
    $stage = 'Google SDK licenses'
    & $manager "--sdk_root=$sdk" --licenses
    Require-Success 'SDK licenses'
    $stage = 'Android emulator and system image installation'
    & $manager "--sdk_root=$sdk" --channel=0 --install 'platform-tools' 'emulator' $image
    Require-Success 'SDK installation'
    $imageFile = Join-Path $sdk 'system-images\android-34\google_apis\x86_64\system.img'
    foreach ($f in @((Join-Path $sdk 'emulator\emulator.exe'),(Join-Path $sdk 'platform-tools\adb.exe'),$imageFile)) {
        if (!(Test-Path -LiteralPath $f)) { throw "Missing SDK component: $f" }
    }
    $stage = 'Create Android virtual device'
    $avdDir = Join-Path $avdHome "$avd.avd"
    $avdIni = Join-Path $avdHome "$avd.ini"
    $avdConfig = Join-Path $avdDir 'config.ini'
    if (!(Test-Path -LiteralPath $avdConfig)) {
        if ((Test-Path -LiteralPath $avdDir) -or (Test-Path -LiteralPath $avdIni)) { throw 'Incomplete AVD exists. Back up Data and inspect before repairing; existing data will not be overwritten.' }
        'no' | & $avdManager create avd --name $avd --package $image --path $avdDir
        Require-Success 'Create virtual device'
    }
    if (!(Test-Path -LiteralPath $avdIni) -or !(Test-Path -LiteralPath $avdConfig)) { throw 'AVD registration not found.' }
    Write-Host 'Setup complete. Klikpro will start Android automatically.' -ForegroundColor Green
} catch {
    $failed = $true
    $detail = "[$stage] $($_.Exception.Message)"
    Write-Host $detail -ForegroundColor Red
    try { $detail | Set-Content -LiteralPath (Join-Path $logs 'setup-error.txt') -Encoding UTF8 } catch {}
    Write-Host 'Setup did not finish. Rerun setup after fixing the issue; existing Android data is preserved.'
} finally {
    if ($transcript) { Stop-Transcript | Out-Null }
}
if ($failed) { exit 1 }
exit 0
