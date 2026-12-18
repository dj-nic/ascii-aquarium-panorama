$ErrorActionPreference="Stop"
Set-Location $PSScriptRoot
$env:CGO_ENABLED="0"
$env:GOARCH="amd64"
$env:GOOS="windows"
go test -buildvcs=false -c -o ../panorama.test.exe .
if ($LASTEXITCODE) {throw "Testbuild"}
& ../panorama.test.exe
if ($LASTEXITCODE) {throw "Tests"}
go build -trimpath -buildvcs=false -o ../Vorschau.exe .
if ($LASTEXITCODE) {throw "Windows"}
$env:GOOS="linux"
$env:GOARCH="arm64"
go build -trimpath -buildvcs=false -o ../renderer .
if ($LASTEXITCODE) {throw "ARM64"}
