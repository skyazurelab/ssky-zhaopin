param(
    [switch]$SkipTest,
    [switch]$SkipSDK
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$server = Join-Path $root "server"
$env:PYTHONIOENCODING = "utf-8"
$sw = [Diagnostics.Stopwatch]::StartNew()

function Assert-LastExit([string]$name) {
    if ($LASTEXITCODE -ne 0) {
        Write-Host "FAIL: $name (exit $LASTEXITCODE)" -ForegroundColor Red
        exit $LASTEXITCODE
    }
}

Write-Host "==> gofmt" -ForegroundColor Cyan
Push-Location $server
try {
    $unformatted = & gofmt -l .
    if ($unformatted) {
        Write-Host "gofmt issues:" -ForegroundColor Red
        $unformatted
        exit 1
    }
} finally { Pop-Location }

Write-Host "==> go build" -ForegroundColor Cyan
Push-Location $server
try { & go build ./...; Assert-LastExit "go build" } finally { Pop-Location }

Write-Host "==> go vet" -ForegroundColor Cyan
Push-Location $server
try { & go vet ./...; Assert-LastExit "go vet" } finally { Pop-Location }

if (-not $SkipTest) {
    $driver = if ($env:RECRUIT_TEST_DRIVER) { $env:RECRUIT_TEST_DRIVER } else { "sqlite" }
    Write-Host "==> go test (driver=$driver)" -ForegroundColor Cyan
    Push-Location $server
    try { & go test ./... -count=1 -timeout 1800s; Assert-LastExit "go test" } finally { Pop-Location }
}

Write-Host "==> contract validators" -ForegroundColor Cyan
Push-Location $root
try {
    & python tools/openapi/validate.py; Assert-LastExit "openapi validate"
    & python tools/openapi/check_examples.py; Assert-LastExit "openapi examples"
    & python tools/openapi/check_capabilities.py; Assert-LastExit "openapi capabilities"
    & python tools/db/check_ddl.py; Assert-LastExit "ddl"
    & python tools/db/gen_schema_from_ddl.py --check; Assert-LastExit "schema check"
    & python tools/domain/check_permissions.py; Assert-LastExit "permissions"
    & python tools/exec/check_routes.py; Assert-LastExit "routes"
} finally { Pop-Location }

if (-not $SkipSDK) {
    Write-Host "==> go sdk" -ForegroundColor Cyan
    Push-Location (Join-Path $root "sdk/go")
    try {
        & go build ./...; Assert-LastExit "sdk go build"
        & go vet ./...; Assert-LastExit "sdk go vet"
    } finally { Pop-Location }

    Write-Host "==> ts sdk" -ForegroundColor Cyan
    Push-Location $root
    try {
        & node sdk/ts/node_modules/typescript/bin/tsc -p sdk/ts/tsconfig.examples.json
        Assert-LastExit "tsc"
    } finally { Pop-Location }
}

$sw.Stop()
Write-Host ("OK: all checks passed in {0:N1}s" -f $sw.Elapsed.TotalSeconds) -ForegroundColor Green