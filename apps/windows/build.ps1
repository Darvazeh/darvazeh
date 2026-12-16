# Build Darvazeh for Windows into dist\x64 and dist\arm64: the WinUI 3 app
# (self-contained, no runtime to install) and darvazehd.exe from core.
# Needs the .NET 10 SDK and Go.
#   ./build.ps1 -Version 1.2.0
param([string]$Version = '0.0.0')
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

foreach ($pair in @(@('x64', 'amd64'), @('arm64', 'arm64'))) {
  $arch, $goarch = $pair
  $out = Join-Path $PSScriptRoot "dist\$arch"
  Remove-Item -Recurse -Force $out -ErrorAction SilentlyContinue

  dotnet publish src\Darvazeh\Darvazeh.csproj -c Release -r "win-$arch" -p:Platform=$arch `
    -p:Version=$Version -p:PublishReadyToRun=false -o $out --nologo
  if ($LASTEXITCODE) { throw "dotnet publish failed for $arch" }

  Push-Location ..\..\core
  $env:GOOS = 'windows'; $env:GOARCH = $goarch; $env:CGO_ENABLED = '0'
  go build -trimpath -ldflags='-s -w' -o (Join-Path $out 'darvazehd.exe') ./cmd/darvazehd
  if ($LASTEXITCODE) { throw "go build failed for $arch" }
  Pop-Location
}
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
Get-ChildItem dist\*\Darvazeh.exe, dist\*\darvazehd.exe | Format-Table FullName, Length
