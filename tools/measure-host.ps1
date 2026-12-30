# Run locally on the test Windows host. Does not start/attach remote control.
param([Parameter(Mandatory=$true)][int]$AirLinkProcessId,[ValidateRange(2,600)][int]$Seconds=30,[string]$OutFile="airlink-samples.csv")
$ErrorActionPreference="Stop"
if (Test-Path -LiteralPath $OutFile) { throw "Select a new CSV filename; refusing to overwrite." }
$p=Get-Process -Id $AirLinkProcessId
if ($p.ProcessName -notmatch '^AirLink(-arm64)?$') {throw "Select the running AirLink or AirLink-arm64 process."}
$startId=$p.StartTime;$prev=$p.TotalProcessorTime.TotalSeconds
$clock=[Diagnostics.Stopwatch]::StartNew();$last=0
$rows=for($i=1;$i -le $Seconds;$i++){
 Start-Sleep -Milliseconds 1000
 $p=Get-Process -Id $AirLinkProcessId
 if($p.StartTime -ne $startId){throw "Process changed; discard trial."}
 $wall=$clock.Elapsed.TotalSeconds;$cpu=$p.TotalProcessorTime.TotalSeconds
 [pscustomobject]@{seconds=[math]::Round($wall,3);cpu_percent_host=[math]::Round(100*($cpu-$prev)/(($wall-$last)*[Environment]::ProcessorCount),3);working_set_MiB=[math]::Round($p.WorkingSet64/1MB,2);private_MiB=[math]::Round($p.PrivateMemorySize64/1MB,2);handles=$p.HandleCount;threads=$p.Threads.Count}
 $prev=$cpu;$last=$wall
}
$rows | Export-Csv -NoTypeInformation -Path $OutFile
Write-Output "Saved aggregate process metrics only. GPU and physical latency are separate measurements."
