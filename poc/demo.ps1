$ErrorActionPreference = "Stop"
$base = "http://127.0.0.1:8000"

function Login([string]$hostName) {
    $raw = curl.exe -s -X POST "$base/api/v1/auth/login" -H "Host: $hostName" -H "Content-Type: application/json" --data-raw "{}"
    $res = $raw | ConvertFrom-Json
    if ($res.code -ne 0) { throw "login failed on $hostName`: $raw" }
    return $res
}

function Get-Jobs([string]$hostName, [string]$token) {
    $raw = curl.exe -s "$base/api/v1/jobs" -H "Host: $hostName" -H "Authorization: Bearer $token"
    return $raw | ConvertFrom-Json
}

$acme = Login "acme.local"
$default = Login "localhost"

$acmeJobs = Get-Jobs "acme.local" $acme.data.token
$defJobs = Get-Jobs "localhost" $default.data.token

Write-Host ("acme jobs:    " + (($acmeJobs.data | ForEach-Object { "$($_.id):$($_.title)" }) -join ", "))
Write-Host ("default jobs: " + (($defJobs.data | ForEach-Object { "$($_.id):$($_.title)" }) -join ", "))

if (($acmeJobs.data | Where-Object { $_.tenant_id -ne 2 }).Count -gt 0) { throw "acme saw other tenants" }
if (($defJobs.data | Where-Object { $_.tenant_id -ne 1 }).Count -gt 0) { throw "default saw other tenants" }

$crossToken = curl.exe -s "$base/api/v1/jobs" -H "Host: acme.local" -H "Authorization: Bearer $($default.data.token)" | ConvertFrom-Json
if ($crossToken.code -ne 401) { throw "expected 401 for tenant/token mismatch, got $($crossToken.code)" }

$crossJob = curl.exe -s "$base/api/v1/jobs/1" -H "Host: acme.local" -H "Authorization: Bearer $($acme.data.token)" | ConvertFrom-Json
if ($crossJob.code -ne 404) { throw "expected 404 for cross-tenant job, got $($crossJob.code)" }

$before = (Get-Jobs "acme.local" $acme.data.token).data.Count
$newJob = curl.exe -s -X POST "$base/api/v1/jobs" -H "Host: acme.local" -H "Content-Type: application/json" -H "Authorization: Bearer $($acme.data.token)" --data-binary "@$PSScriptRoot\data\job.json" | ConvertFrom-Json
if ($newJob.code -ne 0) { throw "create job failed: $($newJob | ConvertTo-Json -Compress)" }
$after = (Get-Jobs "acme.local" $acme.data.token).data.Count
if ($after -ne $before + 1) { throw "acme job count did not grow" }

$defAfter = (Get-Jobs "localhost" $default.data.token).data.Count
if ($defAfter -ne $defJobs.data.Count) { throw "default tenant was affected by acme write" }

Write-Host ""
Write-Host "PASS: tenant isolation, JWT tenant binding, cross-tenant 404, write isolation"
