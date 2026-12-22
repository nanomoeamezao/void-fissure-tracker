param([string]$Output = 'dist\VoidFissures.exe')

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$saved = $env:PATH, $env:GOPATH, $env:GOCACHE, $env:CGO_ENABLED
Push-Location -LiteralPath $PSScriptRoot
try {
    $bin = Join-Path $PSScriptRoot '.tools\go1.27.5\go\bin'
    if (Test-Path -LiteralPath "$bin\go.exe") {
        $env:PATH = "$bin;$env:PATH"
        $env:GOPATH = "$PSScriptRoot\.tools\gopath"
        $env:GOCACHE = "$PSScriptRoot\.tools\gocache"
    }
    $env:CGO_ENABLED = '0'
    go run ./cmd/bundle
    go test -count=1 ./...
    go vet ./...
    deno test --allow-read=ui ui/app_test.js
    go build -trimpath -tags 'desktop,production' -ldflags '-H windowsgui' -o $Output ./cmd/voidfissures
    Get-Item -LiteralPath $Output | Select-Object FullName, Length
} finally {
    $env:PATH, $env:GOPATH, $env:GOCACHE, $env:CGO_ENABLED = $saved
    Pop-Location
}
