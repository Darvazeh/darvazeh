# Build the per-user installers from dist\x64 and dist\arm64 (see ..\build.sh).
#   ./installer/build.ps1 -Version 1.2.0
param([Parameter(Mandatory)][string]$Version)
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

$iscc = (Get-Command iscc.exe -ErrorAction SilentlyContinue).Source
if (-not $iscc) { $iscc = "${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe" }
if (-not (Test-Path $iscc)) {
  choco install innosetup --no-progress -y | Out-Null
  $iscc = "${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe"
}
foreach ($arch in 'x64', 'arm64') {
  & $iscc /Q "/DAppVersion=$Version" "/DArch=$arch" darvazeh.iss
  if ($LASTEXITCODE) { throw "iscc failed for $arch" }
}
Get-ChildItem ..\dist\*.exe | Format-Table Name, Length
