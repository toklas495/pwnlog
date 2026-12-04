# Cross-compile pwnlog into dist/. Usage: $env:VERSION="1.0.0"; ./scripts/build.ps1
$ErrorActionPreference = "Stop"
$Version = if ($env:VERSION) { $env:VERSION } else { "dev" }
$Ldflags = "-s -w -X github.com/toklas495/pwnlog/internal/cli.version=$Version"

New-Item -ItemType Directory -Force -Path dist | Out-Null
$targets = @(
  @{os="windows"; arch="amd64"}, @{os="linux"; arch="amd64"}, @{os="linux"; arch="arm64"},
  @{os="darwin"; arch="arm64"}, @{os="darwin"; arch="amd64"}
)
$env:CGO_ENABLED = "0"
foreach ($t in $targets) {
  $out = "dist/pwnlog-$($t.os)-$($t.arch)"
  if ($t.os -eq "windows") { $out += ".exe" }
  Write-Host "building $out"
  $env:GOOS = $t.os
  $env:GOARCH = $t.arch
  go build -trimpath -ldflags $Ldflags -o $out .
  if ($LASTEXITCODE -ne 0) { throw "build failed for $out" }
}
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
Write-Host "done: dist/"
Get-ChildItem dist | Format-Table Name, Length
