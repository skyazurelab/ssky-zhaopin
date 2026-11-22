param(
    [switch]$SkipMigrate,
    [switch]$Seed,
    [string]$Dsn
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$envFile = Join-Path $root ".env"
if (Test-Path -LiteralPath $envFile) {
    Get-Content -LiteralPath $envFile -Encoding UTF8 | ForEach-Object {
        if ($_ -match '^\s*([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.*)$') {
            $value = $Matches[2].Trim().Trim('"').Trim("'")
            [Environment]::SetEnvironmentVariable($Matches[1], $value, "Process")
        }
    }
}

if (-not $Dsn) {
    if ($env:RECRUIT_DEV_DSN) { $Dsn = $env:RECRUIT_DEV_DSN }
}

Push-Location (Join-Path $root "server")
try {
    if (-not $SkipMigrate) {
        $migrateArgs = @("./hack/migrate")
        if ($Seed) { $migrateArgs += "--seed" }
        if ($Dsn) { $migrateArgs += @("--dsn", $Dsn) }
        Write-Host "==> migrate" -ForegroundColor Cyan
        & go run @migrateArgs
        if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    }
    Write-Host "==> server" -ForegroundColor Cyan
    & go run ./cmd
} finally { Pop-Location }