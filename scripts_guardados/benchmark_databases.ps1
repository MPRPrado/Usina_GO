param(
    [int]$Iterations = 3
)

function Get-ProcessMemorySummary {
    param(
        [string]$ProcessName
    )

    $procs = Get-Process $ProcessName -ErrorAction SilentlyContinue
    if (-not $procs) {
        return [pscustomobject]@{
            Processo        = $ProcessName
            Instancias      = 0
            WorkingSetMB    = 0
            PrivateMemoryMB = 0
        }
    }

    $ws = [math]::Round((($procs | Measure-Object WS -Sum).Sum / 1MB), 2)
    $pm = [math]::Round((($procs | Measure-Object PM -Sum).Sum / 1MB), 2)

    return [pscustomobject]@{
        Processo        = $ProcessName
        Instancias      = $procs.Count
        WorkingSetMB    = $ws
        PrivateMemoryMB = $pm
    }
}

function Invoke-DatabaseBenchmark {
    param(
        [string]$Engine,
        [string]$ProcessName,
        [int]$Iterations
    )

    $before = Get-ProcessMemorySummary -ProcessName $ProcessName
    $json = go run .\scripts_guardados\db_benchmark --engine $Engine --iterations $Iterations --json
    if ($LASTEXITCODE -ne 0) {
        throw "Benchmark do $Engine falhou."
    }

    $after = Get-ProcessMemorySummary -ProcessName $ProcessName
    $result = $json | ConvertFrom-Json

    [pscustomobject]@{
        Engine                  = $result.engine
        Database                = $result.database
        Iterations              = $result.iterations
        TotalMs                 = $result.total_ms
        BeforeWorkingSetMB      = $before.WorkingSetMB
        AfterWorkingSetMB       = $after.WorkingSetMB
        DeltaWorkingSetMB       = [math]::Round(($after.WorkingSetMB - $before.WorkingSetMB), 2)
        BeforePrivateMemoryMB   = $before.PrivateMemoryMB
        AfterPrivateMemoryMB    = $after.PrivateMemoryMB
        DeltaPrivateMemoryMB    = [math]::Round(($after.PrivateMemoryMB - $before.PrivateMemoryMB), 2)
        QueryCount              = $result.queries.Count
    }
}

if (-not $env:POSTGRES_HOST) { $env:POSTGRES_HOST = "localhost" }
if (-not $env:POSTGRES_PORT) { $env:POSTGRES_PORT = "5432" }
if (-not $env:POSTGRES_USER) { $env:POSTGRES_USER = "postgres" }
if (-not $env:POSTGRES_PASSWORD) { $env:POSTGRES_PASSWORD = "123456" }
if (-not $env:POSTGRES_DB) { $env:POSTGRES_DB = "solar_teste_post" }
if (-not $env:POSTGRES_SSLMODE) { $env:POSTGRES_SSLMODE = "disable" }

Write-Host ""
Write-Host "Benchmark de bancos" -ForegroundColor Cyan
Write-Host ""

$mysql = Invoke-DatabaseBenchmark -Engine "mysql" -ProcessName "mysqld" -Iterations $Iterations
$postgres = Invoke-DatabaseBenchmark -Engine "postgres" -ProcessName "postgres" -Iterations $Iterations

@($mysql, $postgres) | Format-Table -AutoSize

Write-Host ""
Write-Host "Consultas detalhadas MySQL" -ForegroundColor Yellow
go run .\scripts_guardados\db_benchmark --engine mysql --iterations $Iterations --json | ConvertFrom-Json | Select-Object -ExpandProperty queries | Select-Object name,ms,result | Format-Table -Wrap -AutoSize

Write-Host ""
Write-Host "Consultas detalhadas PostgreSQL" -ForegroundColor Yellow
go run .\scripts_guardados\db_benchmark --engine postgres --iterations $Iterations --json | ConvertFrom-Json | Select-Object -ExpandProperty queries | Select-Object name,ms,result | Format-Table -Wrap -AutoSize
