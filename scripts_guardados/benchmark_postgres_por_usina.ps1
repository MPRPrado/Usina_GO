param(
    [int]$Iterations = 5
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

function Invoke-PostgresBenchmark {
    param(
        [string]$Database,
        [string]$Label,
        [int]$Iterations
    )

    $env:POSTGRES_DB = $Database
    $before = Get-ProcessMemorySummary -ProcessName "postgres"
    $json = go run .\scripts_guardados\db_benchmark --engine postgres --iterations $Iterations --json
    if ($LASTEXITCODE -ne 0) {
        throw "Benchmark do banco $Database falhou."
    }

    $after = Get-ProcessMemorySummary -ProcessName "postgres"
    $result = $json | ConvertFrom-Json

    [pscustomobject]@{
        Grupo                 = $Label
        Database              = $result.database
        Iterations            = $result.iterations
        TotalMs               = $result.total_ms
        BeforeWorkingSetMB    = $before.WorkingSetMB
        AfterWorkingSetMB     = $after.WorkingSetMB
        DeltaWorkingSetMB     = [math]::Round(($after.WorkingSetMB - $before.WorkingSetMB), 2)
        BeforePrivateMemoryMB = $before.PrivateMemoryMB
        AfterPrivateMemoryMB  = $after.PrivateMemoryMB
        DeltaPrivateMemoryMB  = [math]::Round(($after.PrivateMemoryMB - $before.PrivateMemoryMB), 2)
        QueryCount            = $result.queries.Count
    }
}

if (-not $env:POSTGRES_HOST) { $env:POSTGRES_HOST = "localhost" }
if (-not $env:POSTGRES_PORT) { $env:POSTGRES_PORT = "5432" }
if (-not $env:POSTGRES_USER) { $env:POSTGRES_USER = "postgres" }
if (-not $env:POSTGRES_PASSWORD) { $env:POSTGRES_PASSWORD = "123456" }
if (-not $env:POSTGRES_SSLMODE) { $env:POSTGRES_SSLMODE = "disable" }

$targets = @(
    @{ Label = "Consolidado"; Database = "solar_teste_post" },
    @{ Label = "Por usina"; Database = "solar_usina_001_hist_usina_pe_furusawa" },
    @{ Label = "Por usina"; Database = "solar_usina_004_ete_fmc" },
    @{ Label = "Por usina"; Database = "solar_usina_008_bela_vista" },
    @{ Label = "Por usina"; Database = "solar_usina_009_teresina" },
    @{ Label = "Por usina"; Database = "solar_usina_010_usina_pe_furusawa_novo" }
)

Write-Host ""
Write-Host "Benchmark PostgreSQL: consolidado x por usina" -ForegroundColor Cyan
Write-Host ""

$results = foreach ($target in $targets) {
    Invoke-PostgresBenchmark -Database $target.Database -Label $target.Label -Iterations $Iterations
}

$results | Format-Table -AutoSize

Write-Host ""
Write-Host "Detalhes do consolidado" -ForegroundColor Yellow
$env:POSTGRES_DB = "solar_teste_post"
go run .\scripts_guardados\db_benchmark --engine postgres --iterations $Iterations --json |
    ConvertFrom-Json |
    Select-Object -ExpandProperty queries |
    Select-Object name, ms, result |
    Format-Table -Wrap -AutoSize

Write-Host ""
Write-Host "Detalhes de Teresina (por usina)" -ForegroundColor Yellow
$env:POSTGRES_DB = "solar_usina_009_teresina"
go run .\scripts_guardados\db_benchmark --engine postgres --iterations $Iterations --json |
    ConvertFrom-Json |
    Select-Object -ExpandProperty queries |
    Select-Object name, ms, result |
    Format-Table -Wrap -AutoSize
