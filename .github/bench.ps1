# SDM download-manager benchmark per BENCH_SPEC.md. Loopback only; same VM for every tool.
param([string]$Out='capture',[string]$Tools='')
$ErrorActionPreference = 'Continue'
New-Item -ItemType Directory -Force $Out | Out-Null
$root = 'C:\bench'
Remove-Item $root -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force "$root\srv","$root\ref","$root\dl" | Out-Null
$env:SDM_DATA_DIR = "$root\sdmdata"; New-Item -ItemType Directory -Force $env:SDM_DATA_DIR | Out-Null
$base = 'http://127.0.0.1:8140'
$tests = @(@('big',240), @('small',60), @('flaky',900))
$expected = @{}
$refSize = @{}
$rows = @()
function Row($tool,$test,$run,$seconds,$ok,$shaOk,$notes) {
  $script:rows += [pscustomobject]@{tool=$tool;test=$test;run=$run;seconds=$seconds;ok=$ok;sha_ok=$shaOk;notes="$notes"}
  "$tool | $test | run $run | $seconds s | ok=$ok sha=$shaOk | $notes"
  # flush after every row so a timeout still leaves a usable partial results.json
  $script:rows | ConvertTo-Json -Depth 4 | Out-File "$Out\results.json" -Encoding utf8
}
function Epoch { [double](Get-Date -UFormat %s) }
$scriptStart = 0

# --- IDM modal-dialog dismissal (IDM blocks its CLI queue behind first-run/warning dialogs) ---
Add-Type -AssemblyName System.Windows.Forms,System.Drawing,UIAutomationClient,UIAutomationTypes
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class M4 { [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y); [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint dx,uint dy,uint d,UIntPtr e); }'
function ClickAt($x,$y){ [M4]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 250; [M4]::mouse_event(2,0,0,0,[UIntPtr]::Zero); [M4]::mouse_event(4,0,0,0,[UIntPtr]::Zero) }
$script:uiaRoot = [System.Windows.Automation.AutomationElement]::RootElement
function Shot($n){ try { $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out\$n.png"); $g.Dispose(); $im.Dispose() } catch {} }
function Dismiss-IdmDialogs {
  foreach ($e in $script:uiaRoot.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)) {
    $n = $e.Current.Name; $r = $e.Current.BoundingRectangle
    if ($e.Current.ClassName -eq '#32770' -and $r.Width -lt 560 -and -not $e.Current.IsOffscreen -and $n -imatch '\.bin$|integration|registr|download manager') {
      $txt = ''; foreach ($t in $e.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::Text)))) { $txt += ' ' + $t.Current.Name }
      # rename-confirmation dialog (name vs server file type): No keeps the /f name we passed
      $order = if ($txt -imatch 'file type|matched') { @('No','Yes','OK','Close','Cancel') } else { @('Yes','OK','Close','Cancel') }
      foreach ($btn in $order) {
        $b = $e.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$btn)))
        if ($b) { $br = $b.Current.BoundingRectangle; "dismiss: clicking $btn on '$n'"; ClickAt ([int]($br.X+$br.Width/2)) ([int]($br.Y+$br.Height/2)); Start-Sleep -Milliseconds 800; break }
      }
    }
  }
}

# --- server (absolute script path: the child's working directory is the server dir) ---
$serverPy = "$env:GITHUB_WORKSPACE\.github\bench-server.py"
$py = Start-Process python -ArgumentList $serverPy,'8140' -WorkingDirectory "$root\srv" -PassThru -WindowStyle Hidden -RedirectStandardError "$root\srv-err.txt"
Start-Sleep -Seconds 3
$reqlog = "$root\srv\req.log"
& curl.exe -sS -o "$root\probe" "$base/small"
if (-not (Test-Path "$root\probe") -or (Get-Item "$root\probe").Length -eq 0) {
  "FATAL: bench server did not answer on $base"; Get-Content "$root\srv-err.txt" -ErrorAction SilentlyContinue; exit 1
}

# --- expected hashes (reference copies, not timed) ---
foreach ($t in $tests) {
  # flaky can stall or drop forever: bound each attempt, retry until a full file lands
  $ok = $false
  for ($a = 1; $a -le 8 -and -not $ok; $a++) {
    & curl.exe -sS -C - -m 300 --retry 3 --retry-all-errors -o "$root\ref\$($t[0])" "$base/$($t[0])"
    $ok = (Test-Path "$root\ref\$($t[0])") -and ($LASTEXITCODE -eq 0) -and ((Get-Item "$root\ref\$($t[0])").Length -gt 0)
  }
  if (-not $ok) { "FATAL: reference download of $($t[0]) failed after retries"; exit 1 }
  $expected[$t[0]] = (Get-FileHash "$root\ref\$($t[0])" -Algorithm SHA256).Hash.ToLower()
  $refSize[$t[0]] = (Get-Item "$root\ref\$($t[0])").Length
  "ref $($t[0]) sha256 $($expected[$t[0]]) size $($refSize[$t[0]])"
}
if ($expected['small'] -ne 'c58ffb74399bfcea70d9b333d6cbf8cefd3d483cc8cc675b0c57f18128a448a7') { "WARN small hash differs from the spec" }

# --- tools setup ---
Invoke-WebRequest 'https://github.com/softara1/sdm/releases/download/v1.0.0/SDM-setup.exe' -OutFile "$root\SDM-setup.exe"
$setupSha = (Get-FileHash "$root\SDM-setup.exe" -Algorithm SHA256).Hash.ToLower()
Start-Process "$root\SDM-setup.exe" -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART' -Wait
$sdmExe = "$env:LOCALAPPDATA\Programs\SDM\sdm.exe"
$sdmCli = "$env:LOCALAPPDATA\Programs\SDM\sdm-cli.exe"
$sdmVer = (Get-Item $sdmExe).VersionInfo.ProductVersion
"sdm version $sdmVer, installer sha256 $setupSha"
choco install aria2 -y --no-progress 2>&1 | Select-Object -Last 2
$ariaVer = (& aria2c --version | Select-Object -First 1)
$curlVer = (& curl.exe --version | Select-Object -First 1)
$edgeExe = 'C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe'
$edgeVer = (Get-Item $edgeExe).VersionInfo.ProductVersion
choco install internet-download-manager -y --no-progress 2>&1 | Select-Object -Last 3
$idm = Get-ChildItem 'C:\Program Files (x86)\Internet Download Manager','C:\Program Files\Internet Download Manager' -Filter IDMan.exe -ErrorAction SilentlyContinue | Select-Object -First 1
$idmVer = if ($idm) { (Get-Item $idm.FullName).VersionInfo.ProductVersion } else { $null }
"idm: $($idm.FullName) $idmVer"

@(
 "date (UTC): $([DateTime]::UtcNow.ToString('u'))"
 "os image: $env:ImageOS ($env:RUNNER_ARCH)"
 "sdm: $sdmVer (release v1.0.0, installer sha256 $setupSha)"
 "curl: $curlVer"
 "aria2: $ariaVer"
 "edge: $edgeVer"
 "idm: $idmVer"
) | Out-File "$Out\env.txt"

# --- wait helper ---
# With $needExit the process itself is the completion signal (sdm, curl, aria2: the file may be
# preallocated, so size alone proves nothing). Otherwise (edge, idm: process stays up) completion
# is a full-size file that stops growing. Also records the first byte written.
function Wait-Download {
  param($proc, [string[]]$paths, [int64]$size, [int]$timeoutSec, [bool]$needExit, [bool]$dismissUi=$false)
  $t0 = Epoch; $firstByte = $null; $stable = 0; $tick = 0
  while ((Epoch) - $t0 -lt $timeoutSec) {
    if ($dismissUi -and (++$tick % 20) -eq 0) { Dismiss-IdmDialogs }
    $len = 0
    foreach ($p in $paths) { if (Test-Path $p) { $len += (Get-Item $p).Length } }
    if (-not $firstByte -and $len -gt 0) { $firstByte = Epoch }
    if ($proc -and $proc.HasExited) {
      Start-Sleep -Milliseconds 500
      $len = 0; foreach ($p in $paths) { if (Test-Path $p) { $len += (Get-Item $p).Length } }
      return @{done=($len -ge $size); t0=$t0; firstByte=$firstByte; tEnd=(Epoch)}
    }
    if (-not $needExit -and $len -ge $size) {
      $stable += 1
      if ($stable -ge 5) { return @{done=$true; t0=$t0; firstByte=($firstByte ? $firstByte : (Epoch)); tEnd=(Epoch)} }
    } else { $stable = 0 }
    Start-Sleep -Milliseconds 100
  }
  return @{done=$false; t0=$t0; firstByte=$firstByte; tEnd=(Epoch)}
}

# --- one timed run ---
function Run-Once {
  param($tool,$testName,$run,$timeoutSec,[scriptblock]$start,[string[]]$watchPaths,[string]$finalFile,[bool]$needExit,[bool]$counted=$true)
  $file = Split-Path $finalFile -Leaf
  $dest = Split-Path $finalFile
  New-Item -ItemType Directory -Force $dest | Out-Null
  Remove-Item $reqlog -Force -ErrorAction SilentlyContinue
  $t0 = Epoch
  $proc = & $start $dest $file
  $w = Wait-Download $proc $watchPaths $refSize[$testName] $timeoutSec $needExit ($tool -eq 'idm')
  if ($tool -eq 'idm' -and -not $w.done -and $counted) { Shot "idm-fail-$testName-r$run" }
  $shaOk = $false
  if (Test-Path $finalFile) { $shaOk = ((Get-FileHash $finalFile -Algorithm SHA256).Hash.ToLower() -eq $expected[$testName]) }
  $ok = $w.done -and $shaOk
  $sec = $null; if ($ok) { $sec = [math]::Round($w.tEnd - $t0, 2) }
  $reqs = 0; $firstReq = $null
  if (Test-Path $reqlog) {
    $lines = Get-Content $reqlog
    $reqs = $lines.Count
    if ($reqs -gt 0) { $firstReq = [double]($lines[0].Split(' ')[0]) }
  }
  $note = "requests=$reqs"
  if (-not $ok) { $note += ($w.done ? '; completed but hash mismatch' : '; gave up or timed out') }
  if ($counted) {
    Row $tool $testName $run $sec $ok $shaOk $note
    if ($firstReq) { Row $tool 'start_delay_req' $run ([math]::Round($firstReq - $t0, 2)) $true $true $note }
    if ($w.firstByte) { Row $tool 'start_delay_byte' $run ([math]::Round($w.firstByte - $t0, 2)) $true $true $note }
  }
  Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.ProcessName -match '^(IDMan|msedge|sdm-cli|curl|aria2c)$' } | Stop-Process -Force -ErrorAction SilentlyContinue
  Start-Sleep -Seconds 1
}

$toolDefs = @(
  @{ name='sdm'; needExit=$true; start={ param($d,$f) Start-Process $sdmCli -ArgumentList 'get',"$base/$f",'-o',$d -PassThru -WindowStyle Hidden -RedirectStandardOutput "$d\out.txt" -RedirectStandardError "$d\err.txt" } },
  @{ name='curl'; needExit=$true; start={ param($d,$f) Start-Process curl.exe -ArgumentList '-sS','-o',"$d\$f","$base/$f" -PassThru -WindowStyle Hidden -RedirectStandardError "$d\err.txt" } },
  @{ name='aria2'; needExit=$true; start={ param($d,$f) Start-Process aria2c -ArgumentList '-x16','-s16','--file-allocation=none','--max-tries=50','--summary-interval=0','-d',$d,'-o',$f,"$base/$f" -PassThru -WindowStyle Hidden -RedirectStandardOutput "$d\out.txt" -RedirectStandardError "$d\err.txt" } },
  @{ name='edge'; needExit=$false; start={ param($d,$f)
      $ud = "$d\ud"; New-Item -ItemType Directory -Force "$ud\Default" | Out-Null
      $pref = @{download=@{default_directory=$d; prompt_for_download=$false}} | ConvertTo-Json -Compress -Depth 4
      [IO.File]::WriteAllText("$ud\Default\Preferences", $pref)
      Start-Process $edgeExe -ArgumentList '--headless=new',"--user-data-dir=$ud",'--no-first-run','--disable-gpu',"$base/$f" -PassThru -WindowStyle Hidden } },
  @{ name='idm'; needExit=$false; start={ param($d,$f) if ($idm) { Start-Process $idm.FullName -ArgumentList '/d',"$base/$f",'/n','/q','/p',$d,'/f',$f -PassThru } } }
)

if ($Tools) { $toolDefs = @($toolDefs | Where-Object { ($Tools -split ',') -contains $_.name }) }

# measurement budget starts here; setup time (reference downloads, choco) does not consume it
$scriptStart = Epoch
foreach ($tool in $toolDefs) {
  if ($tool.name -eq 'idm' -and -not $idm) { Row 'idm' 'big' 0 $null $false $false 'IDM trial did not install; row left out per spec'; continue }
  foreach ($t in $tests) {
    $file = $t[0]
    # warmup (not counted): settles first-run dialogs, JIT, IDM registration nags
    Run-Once $tool.name $file 0 $t[1] $tool.start @("$root\dl\$($tool.name)\$file\warm\$file") "$root\dl\$($tool.name)\$file\warm\$file" $tool.needExit $false
    for ($r = 1; $r -le 5; $r++) {
      if ((Epoch) - $scriptStart -gt 8400) { "TIME BUDGET exhausted; stopping early with partial results"; break }
      $d = "$root\dl\$($tool.name)\$file\r$r"
      $watch = @("$d\$file")
      if ($tool.name -eq 'edge') { $watch += "$d\$file.crdownload" }
      if ($tool.name -eq 'aria2') { $watch += "$d\$file.aria2" }
      Run-Once $tool.name $file $r $t[1] $tool.start $watch "$d\$file" $tool.needExit
    }
    if ((Epoch) - $scriptStart -gt 8400) { break }
  }
  if ((Epoch) - $scriptStart -gt 8400) { break }
}

# --- price rows (from official pages, not measured) ---
Row 'sdm' 'price' 0 $null $true $true 'free and open source, GPLv3 (release v1.0.0)'
Row 'curl' 'price' 0 $null $true $true 'free, bundled with Windows'
Row 'aria2' 'price' 0 $null $true $true 'free and open source, GPLv2'
Row 'edge' 'price' 0 $null $true $true 'free, bundled with Windows'
Row 'idm' 'price' 0 $null $true $true '$24.95 lifetime or $11.95/year for 1 PC (internetdownloadmanager.com/buy_idm.html, checked 2026-12-07); 30-day trial used here'

# --- results + medians ---
$rows | ConvertTo-Json -Depth 4 | Out-File "$Out\results.json" -Encoding utf8
$med = @()
foreach ($g in ($rows | Where-Object { $_.ok -and $_.seconds -ne $null } | Group-Object tool,test)) {
  $s = $g.Group.seconds | Sort-Object
  $m = if ($s.Count % 2) { $s[[int]($s.Count/2)] } else { ($s[$s.Count/2 - 1] + $s[$s.Count/2]) / 2 }
  $med += [pscustomobject]@{tool=$g.Group[0].tool; test=$g.Group[0].test; n=$s.Count; median=$m; min=$s[0]; max=$s[-1]}
}
$med | ConvertTo-Json -Depth 4 | Out-File "$Out\medians.json" -Encoding utf8
$med | Format-Table | Out-File "$Out\medians.txt" -Encoding utf8
Copy-Item $reqlog "$Out\req-last.log" -ErrorAction SilentlyContinue
Get-Content "$Out\env.txt"
$global:LASTEXITCODE = 0
exit 0
