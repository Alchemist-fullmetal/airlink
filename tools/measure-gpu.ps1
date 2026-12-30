# Optional Windows diagnostic. No GPU counter output is not evidence of 0% usage.
param([Parameter(Mandatory=$true)][int]$AirLinkProcessId,[ValidateRange(2,300)][int]$Seconds=30,[string]$OutFile="airlink-gpu.csv")
$ErrorActionPreference="Stop"
if(Test-Path -LiteralPath $OutFile){throw "Refusing to overwrite an existing file."}
$p=Get-Process -Id $AirLinkProcessId
if($p.ProcessName -notmatch '^AirLink(-arm64)?$'){throw "Select the exact running AirLink process."}
$started=$p.StartTime;$clock=[Diagnostics.Stopwatch]::StartNew()
$rows=for($i=1;$i -le $Seconds;$i++){
 Start-Sleep -Seconds 1
 if((Get-Process -Id $AirLinkProcessId).StartTime -ne $started){throw "Process changed."}
 $known=$true
 try{$counts=@(Get-CimInstance -ClassName Win32_PerfFormattedData_GPUPerformanceCounters_GPUEngine -Filter ("Name LIKE 'pid_"+$AirLinkProcessId+"_%'") -ErrorAction Stop | Where-Object {$_.Name.StartsWith("pid_"+$AirLinkProcessId+"_",[StringComparison]::OrdinalIgnoreCase)})}catch{$counts=@();$known=$false}
 $r=[ordered]@{seconds=[math]::Round($clock.Elapsed.TotalSeconds,3);counter_provider_available=$known;matched_engines=$counts.Count}
 foreach($kind in @('3D','Copy','VideoEncode','VideoDecode')) {
  $m=@($counts | Where-Object {$_.Name -match ("_engtype_"+[regex]::Escape($kind)+"$")})
  $r["max_"+$kind+"_pct"]=if($m.Count){($m | Measure-Object -Property UtilizationPercentage -Maximum).Maximum}else{$null}
 }
 [pscustomobject]$r
}
$rows | Export-Csv -NoTypeInformation -Path $OutFile
Write-Output "Values are maximum per matching process engine, not total GPU load; blanks mean no available matching sample."
