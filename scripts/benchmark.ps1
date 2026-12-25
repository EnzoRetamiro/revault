$ErrorActionPreference = 'Stop'

function Invoke-BenchmarkTool($Program) {
    & $Program @args
    if ($LASTEXITCODE -ne 0) { throw "$Program failed with exit code $LASTEXITCODE" }
}

$orders = if ($env:ORDERS) { $env:ORDERS } else { '10000' }
$runs = if ($env:RUNS) { $env:RUNS } else { '1' }
if ($orders -notmatch '^[1-9][0-9]*$' -or [int]$orders -gt 1000000 -or
    $runs -notmatch '^[1-9][0-9]*$' -or [int]$runs -lt 1) {
    throw 'Expected ORDERS from 1 to 1000000 and a positive integer RUNS.'
}

$binary = (Resolve-Path -LiteralPath 'bin/revault.exe').Path
$source = Get-Content -LiteralPath 'internal/sandbox/sandbox.go' -Raw
$image = [regex]::Match($source, '(?m)^const Image = "([^"]+)"').Groups[1].Value
$postgres = Invoke-BenchmarkTool docker image inspect --format '{{range .Config.Env}}{{println .}}{{end}}' $image |
    Where-Object { $_ -like 'PG_VERSION=*' } | ForEach-Object { $_.Substring(11) }
if (!$postgres) { throw 'Missing PostgreSQL version in pinned image.' }
$engine = Invoke-BenchmarkTool docker info --format '{{.OperatingSystem}}|{{.NCPU}}|{{.MemTotal}}|{{.ServerVersion}}'
$dockerOS, $dockerCPUs, $dockerMemory, $dockerVersion = $engine -split '\|'
$commit = Invoke-BenchmarkTool git rev-parse HEAD
$dirty = ([bool](Invoke-BenchmarkTool git status --porcelain)).ToString().ToLowerInvariant()
$version = Invoke-BenchmarkTool $binary version
$os = Get-CimInstance Win32_OperatingSystem
$cpu = (Get-CimInstance Win32_Processor).Name -join ', '
$memory = (Get-CimInstance Win32_ComputerSystem).TotalPhysicalMemory

$stamp = [DateTime]::UtcNow.ToString('yyyyMMddTHHmmssZ')
$directory = "results/$stamp-$([guid]::NewGuid().ToString('N').Substring(0,8))"
New-Item -ItemType Directory -Path $directory | Out-Null
Write-Host "Benchmark results in $directory"
$metadata = @"
started_utc=$stamp
orders=$orders
runs=$runs
os=$($os.Caption) $($os.Version) $($os.OSArchitecture)
cpu_model=$cpu
logical_cpus=$([Environment]::ProcessorCount)
memory_bytes=$memory
docker_os=$dockerOS
docker_cpus=$dockerCPUs
docker_memory_bytes=$dockerMemory
docker_server_version=$dockerVersion
postgres_image=$image
postgres_version=$postgres
git_commit=$commit
git_dirty=$dirty
revault_version=$version
"@
$resultPath = (Resolve-Path -LiteralPath $directory).Path
[IO.File]::WriteAllText("$resultPath/metadata.txt", $metadata + [Environment]::NewLine)

for ($i = 1; $i -le [int]$runs; $i++) {
    Write-Host "Run $i/$runs"
    # Copy stdout byte-for-byte, including on Windows PowerShell 5.1 where
    # shell redirection normally converts native output to UTF-16.
    $process = [Diagnostics.Process]::new()
    $process.StartInfo.FileName = $binary
    $process.StartInfo.Arguments = "demo --orders $orders --format json"
    $process.StartInfo.UseShellExecute = $false
    $process.StartInfo.RedirectStandardOutput = $true
    $report = [IO.File]::Create("$resultPath/run-$i.json")
    try {
        [void]$process.Start()
        $process.StandardOutput.BaseStream.CopyTo($report)
        $process.WaitForExit()
        if ($process.ExitCode -ne 0) { exit $process.ExitCode }
    } finally {
        $report.Dispose()
        $process.Dispose()
    }
}
