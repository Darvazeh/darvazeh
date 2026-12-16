# End-to-end check on a real Windows machine (CI): install silently, check the
# service answers and the PAC is set, take a screenshot of the window, then
# uninstall and check every setting is back.
param([Parameter(Mandatory)][string]$Version)
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot\..

$key = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Internet Settings'
$run = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
$pac = 'http://127.0.0.1:8899/proxy.pac'
function Get-Value($path, $name) { (Get-ItemProperty -Path $path -Name $name -ErrorAction SilentlyContinue).$name }

# A Firefox profile, to check user.js is written and removed.
$ff = Join-Path $env:APPDATA 'Mozilla\Firefox\Profiles\smoke.default'
New-Item -ItemType Directory -Force $ff | Out-Null
Set-Content (Join-Path $ff 'prefs.js') ''

$before = Get-Value $key 'AutoConfigURL'
Write-Host "AutoConfigURL before: '$before'"

$setup = "dist\Darvazeh-$Version-windows-x64-setup.exe"
# Not -Wait: in PowerShell 7 it also waits for Darvazeh, which the installer starts.
(Start-Process $setup -ArgumentList '/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART' -PassThru).WaitForExit()
$app = Join-Path $env:LOCALAPPDATA 'Programs\Darvazeh'
if (-not (Test-Path "$app\Darvazeh.exe")) { throw 'not installed' }

# The installer starts Darvazeh; it starts darvazehd and opens its window.
$status = $null
for ($i = 0; $i -lt 30 -and -not $status; $i++) {
  Start-Sleep 1
  try {
    $status = Invoke-RestMethod -Uri 'http://127.0.0.1:8899/api/status' -Headers @{ 'X-Darvazeh' = '1' } -NoProxy -TimeoutSec 2
  } catch { }
}
if (-not $status) { throw 'darvazehd did not answer' }
Write-Host "status: $($status | ConvertTo-Json -Compress -Depth 3)"
# The PAC content type is not text/*, so PowerShell hands back bytes: decode them first.
$pacBody = Invoke-WebRequest -Uri $pac -NoProxy -UseBasicParsing
$pacText = [Text.Encoding]::UTF8.GetString($pacBody.RawContentStream.ToArray())
if ($pacText -notmatch 'FindProxyForURL') { throw "PAC file wrong: $($pacText.Substring(0, [Math]::Min(200, $pacText.Length)))" }

if ((Get-Value $key 'AutoConfigURL') -ne $pac) { throw "AutoConfigURL is '$(Get-Value $key 'AutoConfigURL')'" }
if (-not ((Get-Value $run 'Darvazeh') -like '*Darvazeh.exe*--background')) { throw 'login entry missing' }
if (-not (Select-String -Quiet -SimpleMatch '127.0.0.1:8899/proxy.pac' (Join-Path $ff 'user.js'))) { throw 'Firefox user.js missing' }
if (-not (Get-Process Darvazeh -ErrorAction SilentlyContinue)) { throw 'tray app not running' }

# Starting it again must not start a second copy.
Start-Process "$app\Darvazeh.exe"
Start-Sleep 3
if (@(Get-Process Darvazeh).Count -ne 1) { throw 'second instance kept running' }

# Screenshots: the flyout (opened on first run and again by the second start), then Settings.
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
function Save-Screen($name) {
  $b = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
  $bmp = New-Object System.Drawing.Bitmap $b.Width, $b.Height
  [System.Drawing.Graphics]::FromImage($bmp).CopyFromScreen($b.Location, [System.Drawing.Point]::Empty, $b.Size)
  $path = Join-Path (Get-Location) "dist\$name.png"
  $bmp.Save($path)
  # Also in the log, folded, for reviewers who cannot download artifacts.
  Write-Host "::group::$name.png (base64)"
  Write-Host "BEGIN $name"
  Write-Host ([Convert]::ToBase64String([IO.File]::ReadAllBytes($path)))
  Write-Host "END $name"
  Write-Host '::endgroup::'
}
Start-Sleep 4
Save-Screen 'screenshot-flyout'
Stop-Process -Name Darvazeh -Force
Start-Sleep 1
Start-Process "$app\Darvazeh.exe" -ArgumentList '--settings'
Start-Sleep 8
Save-Screen 'screenshot-settings'
if (-not (Get-Process Darvazeh -ErrorAction SilentlyContinue)) { throw 'app exited after opening Settings' }
Get-Content (Join-Path $env:LOCALAPPDATA 'Darvazeh\app.log') -ErrorAction SilentlyContinue

(Start-Process "$app\unins000.exe" -ArgumentList '/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART' -PassThru).WaitForExit()
# The uninstaller copies itself to %TEMP% and returns at once; wait for the files to go.
for ($i = 0; $i -lt 30 -and (Test-Path "$app\Darvazeh.exe"); $i++) { Start-Sleep 1 }
Start-Sleep 3
$after = Get-Value $key 'AutoConfigURL'
if ($after -ne $before) { throw "AutoConfigURL not restored: '$after'" }
if (Get-Value $run 'Darvazeh') { throw 'login entry left behind' }
if (Test-Path (Join-Path $ff 'user.js')) { throw 'Firefox user.js left behind' }
if (Get-Process Darvazeh, darvazehd -ErrorAction SilentlyContinue) { throw 'process left running' }
if (Test-Path "$app\Darvazeh.exe") { throw 'files left behind' }
Write-Host 'install, run and uninstall: OK'
