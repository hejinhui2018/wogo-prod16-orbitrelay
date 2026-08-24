$ErrorActionPreference='Stop'
$d=Join-Path $PWD '.smoke-data'
go run ./cmd/orbitrelay -data $d
Write-Output 'SMOKE=PASS'
