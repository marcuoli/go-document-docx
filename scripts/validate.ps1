[CmdletBinding()]
param([string]$GoExecutable = 'go', [switch]$Race, [switch]$Scan, [switch]$Standards)
$ErrorActionPreference = 'Stop'
$project = Join-Path $(if ($env:DEVELOPMENT_ROOT) { $env:DEVELOPMENT_ROOT } elseif ($env:RUNNER_TEMP) { Join-Path $env:RUNNER_TEMP 'development' } else { 'V:\Development' }) 'go-document-docx'
$run = [DateTime]::UtcNow.ToString('yyyyMMdd-HHmmss')
$output = Join-Path $project "artifacts\runs\validate-$run"
$scratch = Join-Path $project "tmp\validate-$run"
$names = @('TEMP', 'TMP', 'TMPDIR', 'GOTMPDIR', 'GOCACHE', 'GOMODCACHE', 'GOWORK', 'GOTOOLCHAIN', 'GOFLAGS', 'CGO_ENABLED')
$saved = @{}
foreach ($key in $names) { $saved[$key] = [Environment]::GetEnvironmentVariable($key, 'Process') }
function Invoke-Go([string[]]$Arguments) {
    & $GoExecutable @Arguments
    if ($LASTEXITCODE -ne 0) { throw "Go check failed: $($Arguments -join ' ')" }
}
Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    $env:TEMP = $scratch; $env:TMP = $scratch; $env:TMPDIR = $scratch
    $env:GOTMPDIR = Join-Path $scratch 'go-build'
    $env:GOCACHE = Join-Path $project 'caches\go-build'
    $env:GOMODCACHE = Join-Path $project 'caches\go-modules'
    New-Item -ItemType Directory -Path $scratch, $output, $env:GOTMPDIR, $env:GOCACHE, $env:GOMODCACHE -Force | Out-Null
    $env:GOWORK = 'off'; $env:GOTOOLCHAIN = 'local'; $env:GOFLAGS = '-mod=readonly'; $env:CGO_ENABLED = '0'
    if ((& $GoExecutable env GOVERSION) -ne 'go1.27.5') { throw 'Go 1.27.5 is required' }
    if ($Standards -or $env:GO_STANDARDS_CLI) {
        $cli = $env:GO_STANDARDS_CLI
        if (!$cli -or ![IO.Path]::IsPathFullyQualified($cli) -or (Get-FileHash -LiteralPath $cli -Algorithm SHA256).Hash -ne '15B1B941D6CB05A5C62E6F616B63A46DEA4E15DEA29DDEDF9928D78C3784AA6B') {
            throw 'Set GO_STANDARDS_CLI to the verified v0.1.0 Windows amd64 executable'
        }
        & $cli -root . -policy .go-standards.json
        if ($LASTEXITCODE -ne 0) { throw 'Standards validation failed' }
    }
    $goroot = & $GoExecutable env GOROOT
    $unformatted = @(& (Join-Path $goroot 'bin\gofmt.exe') -l .)
    if ($LASTEXITCODE -ne 0 -or $unformatted.Count) { throw "Formatting required: $unformatted" }
    Invoke-Go -Arguments @('test', '-count=1', './...')
    Invoke-Go -Arguments @('vet', './...')
    Invoke-Go -Arguments @('mod', 'verify')
    Invoke-Go -Arguments @('build', './...')
    if ($Race) {
        $env:CGO_ENABLED = '1'
        try { Invoke-Go -Arguments @('test', '-race', '-count=1', './...') }
        finally { $env:CGO_ENABLED = '0' }
    }
    # Keep the established small report path independent from extended authoring.
    $legacy = @(Invoke-Go -Arguments @('list', '-deps', './examples/report'))
    $legacy | Set-Content -LiteralPath (Join-Path $output 'legacy-dependencies.txt')
    if ($legacy -match 'docxgo|beevik/etree|golang.org/x/net/html|go-document-docx/editing|go-filesystems/cfb') { throw 'Extended authoring entered legacy imports' }
    foreach ($example in @('report', 'authoring', 'text-attachment')) {
        $binary = Join-Path $output "$example-example.exe"
        Invoke-Go -Arguments @('build', '-trimpath', '-buildvcs=false', '-o', $binary, "./examples/$example")
        & $GoExecutable version -m $binary | Set-Content -LiteralPath (Join-Path $output "$example-build-metadata.txt")
        if ($LASTEXITCODE -ne 0) { throw 'Build metadata inspection failed' }
        if ($Scan) { Invoke-Go -Arguments @('run', 'golang.org/x/vuln/cmd/govulncheck@v1.11.0', '-mode=binary', $binary) }
    }
    & $GoExecutable env -json GOVERSION GOOS GOARCH CGO_ENABLED GOWORK GOFLAGS | Set-Content -LiteralPath (Join-Path $output 'build-settings.json')
    if ($LASTEXITCODE -ne 0) { throw 'Build configuration inspection failed' }
    Invoke-Go -Arguments @('list', '-m', '-json', 'all') | Set-Content -LiteralPath (Join-Path $output 'modules.json')
    if ($Scan) { Invoke-Go -Arguments @('run', 'golang.org/x/vuln/cmd/govulncheck@v1.11.0', './...') }
    Write-Output "Validated native examples and source. Evidence: $output"
}
finally {
    foreach ($key in $names) { [Environment]::SetEnvironmentVariable($key, $saved[$key], 'Process') }
    Pop-Location
}
