# Klikpro Android Portable - download official SDK components into this folder.
# No Android Studio, no LDPlayer, no global Java installation.
[CmdletBinding()]
param()
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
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
$jdkUrl = 'https://aka.ms/download-jdk/microsoft-jdk-21.0.12-windows-x64.zip'
$jdkHashUrl = "$jdkUrl.sha256sum.txt"
$work = Join-Path $root 'Engine\.setup-temp'
$failed = $false
$transcript = $false

function Require-Success([string]$stage) {
    if ($LASTEXITCODE -ne 0) { throw "$stage failed (exit $LASTEXITCODE)." }
}
function Get-VerifiedArchive([string]$url, [string]$dest, [string]$hash) {
    if ($hash -notmatch '^[a-fA-F0-9]{64}$') { throw 'Invalid published SHA256.' }
    if (Test-Path -LiteralPath $dest) {
        if ((Get-FileHash -LiteralPath $dest -Algorithm SHA256).Hash -eq $hash) { return }
        Remove-Item -LiteralPath $dest -Force
    }
    $partial = "$dest.partial"
    if (Test-Path -LiteralPath $partial) { Remove-Item -LiteralPath $partial -Force }
    Write-Host "Downloading $url"
    Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile $partial
    if ((Get-FileHash -LiteralPath $partial -Algorithm SHA256).Hash -ne $hash) {
        Remove-Item -LiteralPath $partial -Force
        throw 'Download checksum mismatch. Archive will not be executed.'
    }
    Move-Item -LiteralPath $partial -Destination $dest -Force
}
try {
    foreach ($dir in @($sdk,$avdHome,$androidHome,$logs,$work)) {
        New-Item -ItemType Directory -Path $dir -Force | Out-Null
    }
    Start-Transcript -Path (Join-Path $logs 'setup-android.txt') -Append | Out-Null
    $transcript = $true
    if (-not [Environment]::Is64BitOperatingSystem) { throw 'Windows x64 required.' }
    $drive = Get-Item -LiteralPath $root
    if ($drive.PSDrive.Free -lt 15GB) { throw 'At least 15 GB free disk recommended for first setup.' }
    Write-Host 'Klikpro Android Portable | Setup Android 14' -ForegroundColor Cyan
    Write-Host 'Official Google SDK packages and Microsoft OpenJDK are downloaded to Engine.'
    Write-Host 'No permanent Windows changes are made by this script.'
    Write-Host 'Review and accept the Android SDK licenses yourself when prompted.'
    $java = Join-Path $jdk 'bin\java.exe'
    if (-not (Test-Path -LiteralPath $java)) {
        $hashResponse = Invoke-WebRequest -UseBasicParsing -Uri $jdkHashUrl
        $hash = [regex]::Match([string]$hashResponse.Content,'[a-fA-F0-9]{64}').Value
        $archive = Join-Path $work 'jdk.zip'
        Get-VerifiedArchive $jdkUrl $archive $hash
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
    & $manager "--sdk_root=$sdk" --licenses
    Require-Success 'SDK licenses'
    & $manager "--sdk_root=$sdk" --channel=0 --install 'platform-tools' 'emulator' $image
    Require-Success 'SDK installation'
    $imageFile = Join-Path $sdk 'system-images\android-34\google_apis\x86_64\system.img'
    foreach ($f in @((Join-Path $sdk 'emulator\emulator.exe'),(Join-Path $sdk 'platform-tools\adb.exe'),$imageFile)) {
        if (!(Test-Path -LiteralPath $f)) { throw "Missing SDK component: $f" }
    }
    $avdDir = Join-Path $avdHome "$avd.avd"
    $avdIni = Join-Path $avdHome "$avd.ini"
    $avdConfig = Join-Path $avdDir 'config.ini'
    if (!(Test-Path -LiteralPath $avdConfig)) {
        if ((Test-Path -LiteralPath $avdDir) -or (Test-Path -LiteralPath $avdIni)) { throw 'Incomplete AVD exists. Back up Data and inspect before repairing; existing data will not be overwritten.' }
        'no' | & $avdManager create avd --name $avd --package $image --path $avdDir
        Require-Success 'Create virtual device'
    }
    if (!(Test-Path -LiteralPath $avdIni) -or !(Test-Path -LiteralPath $avdConfig)) { throw 'AVD registration not found.' }
    Write-Host 'Setup complete. Next: enable Windows Hypervisor Platform if necessary, then Jalankan Android.' -ForegroundColor Green
} catch {
    $failed = $true
    Write-Host $_.Exception.Message -ForegroundColor Red
    Write-Host 'Setup did not finish. Rerun setup after fixing the issue; existing Android data is preserved.'
} finally {
    if ($transcript) { Stop-Transcript | Out-Null }
}
if ($failed) { [void](Read-Host 'Press Enter to close'); exit 1 }
[void](Read-Host 'Press Enter to return to Klikpro')
exit 0
