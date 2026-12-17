$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$env:GOENV = 'off'
$env:GOWORK = 'off'
$env:GOTOOLCHAIN = 'local'
$env:GOFLAGS = ''
$env:GOEXPERIMENT = ''
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:GOAMD64 = 'v1'
$env:CGO_ENABLED = '0'

if ((go env GOVERSION) -ne 'go1.27.5') { throw 'Use Go 1.27.5 for this build.' }
$unformatted = gofmt -l .
if ($LASTEXITCODE -or $unformatted) { throw "Run gofmt on $unformatted" }
go vet ./...
if ($LASTEXITCODE) { throw 'go vet failed' }
go test -count=1 ./...
if ($LASTEXITCODE) { throw 'Tests failed' }
New-Item -ItemType Directory -Force dist | Out-Null
windres -i version.rc -O coff -o version_windows_amd64.syso
if ($LASTEXITCODE) { throw 'Version resource compilation failed' }
go build -trimpath -buildvcs=false -ldflags='-H=windowsgui -s -w -buildid=' -o dist/Flywheel-Lumen.exe .
if ($LASTEXITCODE) { throw 'Build failed' }
Get-FileHash dist/Flywheel-Lumen.exe -Algorithm SHA256 | Format-List Hash
