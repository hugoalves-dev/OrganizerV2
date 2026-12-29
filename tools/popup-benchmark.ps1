param(
    [string]$WailsPopup,
    [string]$RustOrganizer,
    [ValidateRange(1, 100)][int]$Runs = 20,
    [ValidateRange(1, 3600)][int]$DurationSeconds = 6,
    [string]$OutputPath = (Join-Path $env:TEMP ("organizer-popup-benchmark-" + [guid]::NewGuid().ToString('N') + '.csv')),
    [switch]$SelfTest
)

$ErrorActionPreference = 'Stop'
$invariantCulture = [System.Globalization.CultureInfo]::InvariantCulture
[System.Threading.Thread]::CurrentThread.CurrentCulture = $invariantCulture
[System.Threading.Thread]::CurrentThread.CurrentUICulture = $invariantCulture

function ConvertTo-NativeArgument([string]$Value) {
    if ($Value.Length -gt 0 -and $Value -notmatch '[\s"]') { return $Value }
    $result = [System.Text.StringBuilder]::new()
    [void]$result.Append('"')
    $slashes = 0
    foreach ($character in $Value.ToCharArray()) {
        if ($character -eq '\') {
            $slashes++
            continue
        }
        if ($character -eq '"') {
            [void]$result.Append(('\' * (2 * $slashes + 1)))
            [void]$result.Append('"')
            $slashes = 0
            continue
        }
        if ($slashes -gt 0) {
            [void]$result.Append(('\' * $slashes))
            $slashes = 0
        }
        [void]$result.Append($character)
    }
    if ($slashes -gt 0) { [void]$result.Append(('\' * (2 * $slashes))) }
    [void]$result.Append('"')
    return $result.ToString()
}

function Get-Percentile([double[]]$Values, [double]$Percentile) {
    $ordered = @($Values | Sort-Object)
    if ($ordered.Count -eq 0) { return [double]::NaN }
    $index = [Math]::Max(0, [Math]::Ceiling(($Percentile / 100.0) * $ordered.Count) - 1)
    return [double]$ordered[$index]
}

function Get-ProcessTreeUsage([int]$RootProcessId) {
    $processes = @(Get-CimInstance -ClassName Win32_Process -Property ProcessId, ParentProcessId)
    $ids = [System.Collections.Generic.HashSet[int]]::new()
    [void]$ids.Add($RootProcessId)
    $changed = $true
    while ($changed) {
        $changed = $false
        foreach ($process in $processes) {
            if ($ids.Contains([int]$process.ParentProcessId) -and $ids.Add([int]$process.ProcessId)) {
                $changed = $true
            }
        }
    }
    $live = @(
        foreach ($id in $ids) {
            Get-Process -Id $id -ErrorAction SilentlyContinue
        }
    )
    if ($live.Count -eq 0) { throw "Popup process $RootProcessId exited before resource sampling" }
    $private = ($live | Measure-Object -Property PrivateMemorySize64 -Sum).Sum
    $working = ($live | Measure-Object -Property WorkingSet64 -Sum).Sum
    $cpu = ($live | ForEach-Object { $_.TotalProcessorTime.TotalMilliseconds } | Measure-Object -Sum).Sum
    return [pscustomobject]@{
        ProcessCount = $live.Count
        PrivateMB = [Math]::Round($private / 1MB, 2)
        WorkingSetMB = [Math]::Round($working / 1MB, 2)
        CpuMs = [Math]::Round($cpu, 2)
    }
}

function Invoke-PopupTrial([string]$Name, [string]$Executable, [bool]$InternalMode, [int]$RunNumber, [string]$SampleFile) {
    $probe = [System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback, 0)
    $probe.Start()
    $port = ([System.Net.IPEndPoint]$probe.LocalEndpoint).Port
    $probe.Stop()

    $listener = [System.Net.HttpListener]::new()
    $listener.Prefixes.Add("http://127.0.0.1:$port/")
    $listener.Start()
    $token = [guid]::NewGuid().ToString('N')
    $choices = '[{"id":"current","name":"Downloads"}]'
    $arguments = @(
        '--file', $SampleFile,
        '--category', 'Compacted',
        '--event', "benchmark-$RunNumber",
        '--callback', "127.0.0.1:$port",
        '--token', $token,
        '--duration', [string]$DurationSeconds,
        '--position', 'bottom_right',
        '--drag-enabled=true',
        '--choices', $choices,
        '--open-file=true',
        '--open-location=true',
        '--confirm=true'
    )
    if ($InternalMode) { $arguments = @('--internal-popup') + $arguments }
    $argumentLine = (@($arguments | ForEach-Object { ConvertTo-NativeArgument ([string]$_) }) -join ' ')
    $logId = [guid]::NewGuid().ToString('N')
    $stdoutPath = Join-Path $env:TEMP "organizer-popup-benchmark-$logId.stdout.log"
    $stderrPath = Join-Path $env:TEMP "organizer-popup-benchmark-$logId.stderr.log"

    $process = $null
    try {
        $ready = $listener.GetContextAsync()
        $watch = [System.Diagnostics.Stopwatch]::StartNew()
        Write-Host "Benchmark $Name run $RunNumber"
        $process = Start-Process -FilePath $Executable -ArgumentList $argumentLine -PassThru -RedirectStandardOutput $stdoutPath -RedirectStandardError $stderrPath
        if (-not $ready.Wait([TimeSpan]::FromSeconds(20))) {
            $process.Refresh()
            $state = if ($process.HasExited) { "exited with $($process.ExitCode)" } else { 'still running' }
            $stdout = if (Test-Path -LiteralPath $stdoutPath) { Get-Content -LiteralPath $stdoutPath -Raw } else { '' }
            $stderr = if (Test-Path -LiteralPath $stderrPath) { Get-Content -LiteralPath $stderrPath -Raw } else { '' }
            throw "$Name run $RunNumber did not send READY within 20 seconds ($state). stdout=$stdout stderr=$stderr"
        }
        $context = $ready.GetAwaiter().GetResult()
        $supplied = $context.Request.Headers['X-Organizer-Key']
        if ($context.Request.Url.AbsolutePath -ne '/ready' -or $supplied -cne $token) {
            $context.Response.StatusCode = 401
            $context.Response.Close()
            throw "$Name run $RunNumber sent an invalid READY callback"
        }
        $context.Response.StatusCode = 204
        $context.Response.Close()
        $watch.Stop()
        Start-Sleep -Milliseconds 250
        $usageFirst = Get-ProcessTreeUsage $process.Id
        Start-Sleep -Milliseconds 500
        $usageLast = Get-ProcessTreeUsage $process.Id
        $deadline = [DateTime]::UtcNow.AddSeconds($DurationSeconds + 15)
        $nextRequest = $listener.GetContextAsync()
        while (-not $process.HasExited -and [DateTime]::UtcNow -lt $deadline) {
            if (-not $nextRequest.Wait(100)) { continue }
            $requestContext = $nextRequest.GetAwaiter().GetResult()
            $expectedPath = $requestContext.Request.Url.AbsolutePath -in @('/ready', '/action')
            $authorized = $requestContext.Request.Headers['X-Organizer-Key'] -ceq $token
            if ($expectedPath -and $authorized -and $requestContext.Request.Headers['Origin'] -eq '') {
                $requestContext.Response.StatusCode = 204
            } else {
                $requestContext.Response.StatusCode = 401
            }
            $requestContext.Response.Close()
            $nextRequest = $listener.GetContextAsync()
        }
        if (-not $process.HasExited) {
            $process.Kill()
            throw "$Name run $RunNumber did not dismiss after the configured timeout"
        }
        Remove-Item -LiteralPath $stdoutPath,$stderrPath -ErrorAction SilentlyContinue
        return [pscustomobject]@{
            Implementation = $Name
            Run = $RunNumber
            CacheState = if ($RunNumber -eq 1) { 'first-process' } else { 'warm-cache' }
            ReadyMs = [Math]::Round($watch.Elapsed.TotalMilliseconds, 2)
            ProcessCount = [Math]::Max($usageFirst.ProcessCount, $usageLast.ProcessCount)
            PrivateMB = [Math]::Max($usageFirst.PrivateMB, $usageLast.PrivateMB)
            WorkingSetMB = [Math]::Max($usageFirst.WorkingSetMB, $usageLast.WorkingSetMB)
            CpuMs = $usageLast.CpuMs
            SnapshotAfterReadyMs = '250;750'
            ExitCode = $process.ExitCode
        }
    }
    finally {
        if ($process -and -not $process.HasExited) { $process.Kill() }
        $listener.Stop()
        $listener.Close()
    }
}

if ($SelfTest) {
    $quoted = ConvertTo-NativeArgument 'C:\Organizer Test 日本語\file name.zip'
    if ($quoted -ne '"C:\Organizer Test 日本語\file name.zip"') { throw "Argument quoting failed: $quoted" }
    if ((Get-Percentile -Values @(1, 2, 3, 4, 5) -Percentile 95) -ne 5) { throw 'Percentile calculation failed' }
    if (([double]1.5).ToString() -ne '1.5') { throw 'Numeric CSV formatting is not invariant' }
    'Benchmark helper checks passed.'
    exit 0
}

if ([string]::IsNullOrWhiteSpace($WailsPopup) -or [string]::IsNullOrWhiteSpace($RustOrganizer)) {
    throw 'Pass -WailsPopup and -RustOrganizer executable paths.'
}
if (-not (Test-Path -LiteralPath $WailsPopup -PathType Leaf)) { throw "Wails popup not found: $WailsPopup" }
if (-not (Test-Path -LiteralPath $RustOrganizer -PathType Leaf)) { throw "Rust Organizer executable not found: $RustOrganizer" }

$sampleFile = Join-Path $env:TEMP ("Organizer benchmark " + [guid]::NewGuid().ToString('N') + ' 日本語 file.txt')
Set-Content -LiteralPath $sampleFile -Value 'Organizer popup benchmark sample' -NoNewline
Write-Host "Sample file for this run: $sampleFile"
$results = [System.Collections.Generic.List[object]]::new()
for ($run = 1; $run -le $Runs; $run++) {
    $results.Add((Invoke-PopupTrial 'v0.0.174-wails' $WailsPopup $false $run $sampleFile))
    $results.Add((Invoke-PopupTrial 'rust-egui' $RustOrganizer $true $run $sampleFile))
}
$results | Export-Csv -LiteralPath $OutputPath -NoTypeInformation -Encoding utf8

$summary = foreach ($group in ($results | Group-Object Implementation, CacheState)) {
    $ready = @($group.Group | ForEach-Object { [double]$_.ReadyMs })
    [pscustomobject]@{
        Group = $group.Name
        Runs = $ready.Count
        ReadyMedianMs = [Math]::Round((Get-Percentile $ready 50), 2)
        ReadyP95Ms = [Math]::Round((Get-Percentile $ready 95), 2)
        MedianPrivateMB = [Math]::Round((Get-Percentile @($group.Group | ForEach-Object { [double]$_.PrivateMB }) 50), 2)
        MaxPrivateMB = [Math]::Round((($group.Group | Measure-Object -Property PrivateMB -Maximum).Maximum), 2)
        MedianWorkingSetMB = [Math]::Round((Get-Percentile @($group.Group | ForEach-Object { [double]$_.WorkingSetMB }) 50), 2)
        MaxWorkingSetMB = [Math]::Round((($group.Group | Measure-Object -Property WorkingSetMB -Maximum).Maximum), 2)
        MedianCpuMs = [Math]::Round((Get-Percentile @($group.Group | ForEach-Object { [double]$_.CpuMs }) 50), 2)
        CpuP95Ms = [Math]::Round((Get-Percentile @($group.Group | ForEach-Object { [double]$_.CpuMs }) 95), 2)
        MaxCpuMs = [Math]::Round((($group.Group | Measure-Object -Property CpuMs -Maximum).Maximum), 2)
    }
}
$summary | Format-Table -AutoSize
"CSV: $OutputPath"
