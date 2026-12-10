#Requires -Version 5.1
$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

Write-Host "==> Generate icon"
go run ./cmd/genicon .

Write-Host "==> Fetch modules"
go get fyne.io/systray@latest
go get golang.org/x/sys@latest
go mod tidy

Write-Host "==> Embed Windows resources (icon + manifest)"
$syso = Join-Path $PSScriptRoot "cmd\github-speedup\resource.syso"
if (Test-Path $syso) { Remove-Item $syso -Force }

$goversioninfo = Join-Path (Join-Path $env:USERPROFILE "go\bin") "goversioninfo.exe"
if (-not (Test-Path $goversioninfo)) {
    go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest
}
& $goversioninfo -icon "assets/icon.ico" -manifest "assets/app.manifest" -o $syso versioninfo.json

New-Item -ItemType Directory -Force -Path dist | Out-Null
$out = Join-Path $PSScriptRoot "dist\GitHubSpeedup.exe"

Write-Host "==> Build $out"
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags "-s -w -H windowsgui" -o $out ./cmd/github-speedup

Write-Host "Done:" (Get-Item $out).FullName
Write-Host ("Size: {0:N1} KB" -f ((Get-Item $out).Length / 1KB))
