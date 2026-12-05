param([string]$Exe,[string]$Cli,[string]$Pre,[string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class WinApi { [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int c); }'
New-Item -ItemType Directory -Force $Out | Out-Null
$ws = New-Object -ComObject WScript.Shell
$script:p = $null
$script:log = @()
function Log($m) { $script:log += $m; "$Pre : $m" }
function Hide-Term { Get-Process msedge,msedgewebview2 -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Get-Process WindowsTerminal,OpenConsole -ErrorAction SilentlyContinue | ForEach-Object { if ($_.MainWindowHandle -ne 0) { [WinApi]::ShowWindow($_.MainWindowHandle, 6) | Out-Null } } }
function KillApp { Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.ProcessName -match '^(sdm|munazzil|misterdownloadmanager|mdm|yt-dlp|ffmpeg)' -and $_.ProcessName -ne 'ffmpegrec' } | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 2 }
function Snap($n){ Hide-Term; try { if ($script:p -and -not $script:p.HasExited) { $ws.AppActivate($script:p.Id) | Out-Null } } catch {}; Start-Sleep -Milliseconds 500; $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out/$Pre-$n.png"); $g.Dispose(); $im.Dispose() }
function Start-App { $script:p = Start-Process -FilePath $Exe -PassThru; Start-Sleep -Seconds 8; Hide-Term; $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1 }
$data = Join-Path $env:RUNNER_TEMP "data-$Pre"
$dl = Join-Path $env:RUNNER_TEMP "dl-$Pre"
Remove-Item $data -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory -Force $data | Out-Null
New-Item -ItemType Directory -Force $dl | Out-Null
$env:SDM_DATA_DIR = $data
KillApp
$lang = if ($Pre -like '*ar') { 'ar' } else { 'en' }
if ($lang -eq 'ar') {
  Start-App; Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 3
  foreach ($f in Get-ChildItem $data -Recurse -File -Filter *.json) { $t = Get-Content $f.FullName -Raw
    if ($t -match '"language_asked"') { $j = $t | ConvertFrom-Json
      $j.settings | Add-Member -NotePropertyName language -NotePropertyValue 'ar' -Force
      $j.settings | Add-Member -NotePropertyName language_asked -NotePropertyValue $true -Force
      $j | ConvertTo-Json -Depth 50 | Set-Content $f.FullName -Encoding UTF8 } }
}

# ---- local test server with one file per type ----
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class M3 { [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y); [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint dx,uint dy,uint d,UIntPtr e); }'
function Full($n){ Hide-NoEdge; $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out/$Pre-$n.png"); $g.Dispose(); $im.Dispose() }
function Hide-NoEdge { }
function Click($x,$y){ [M3]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; [M3]::mouse_event(2,0,0,0,[UIntPtr]::Zero); [M3]::mouse_event(4,0,0,0,[UIntPtr]::Zero) }
# Edge first-run page must not cover the shots
New-Item -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' -Force | Out-Null
New-ItemProperty -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' -Name HideFirstRunExperience -Value 1 -PropertyType DWord -Force | Out-Null
$openLog = Join-Path $env:RUNNER_TEMP "open-$Pre.log"; Remove-Item $openLog -ErrorAction SilentlyContinue
$env:SDM_OPEN_LOG = $openLog
# legal files next to the exe, as the installer puts them
$exeDir = Split-Path $Exe
Copy-Item (Join-Path $exeDir '..\..\ATTRIBUTION.md') (Join-Path $exeDir 'ATTRIBUTION.txt') -Force
Copy-Item (Join-Path $exeDir '..\..\LICENSE') (Join-Path $exeDir 'LICENSE.txt') -Force
function ResetApp { KillApp; Remove-Item $data -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory -Force $data | Out-Null }

# ---------- A: every link of the About window ----------
Start-App
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2
$links = if ($lang -eq 'ar') {
  @(@('home',750,425),@('source',611,425),@('licenses',435,425),@('support',626,447),@('credit',570,472))
} else {
  @(@('home',448,425),@('source',522,425),@('licenses',618,425),@('support',452,448),@('credit',480,472))
}
foreach ($l in $links) {
  & $Exe /show about; Start-Sleep -Seconds 3; $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1
  Full "about-$($l[0])-before"
  Click $l[1] $l[2]; Start-Sleep -Seconds 5
  Full "about-$($l[0])-after"
  Get-Process msedge,msedgewebview2,chrome,firefox,notepad -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
  Start-Sleep -Seconds 1; $ws.AppActivate($script:p.Id) | Out-Null; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1
}
Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue
if (Test-Path $openLog) { Copy-Item $openLog "$Out/$Pre-about-open-log.txt" }

# ---------- B: error dialog for a dead address ----------
ResetApp; Start-App
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2
& $Exe /show addurl; Start-Sleep -Seconds 3; $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1
$ws.SendKeys('http://127.0.0.1:9/dead.bin'); Start-Sleep -Seconds 1; Full 'err-1-typed'
$ws.SendKeys('{ENTER}')
foreach ($i in 2..6) { Start-Sleep -Seconds 4; Full "err-$i" }
Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue

# ---------- C: torrent through a local swarm ----------
ResetApp
$sw = Join-Path $exeDir 'examples\swarm.exe'
if (Test-Path $sw) {
  $swd = Join-Path $env:RUNNER_TEMP 'swarm'
  $sp = Start-Process -FilePath $sw -ArgumentList $swd,'40','2','6969','lsd','64' -PassThru -RedirectStandardOutput "$Out\$Pre-swarm-out.txt" -WindowStyle Hidden
  Start-Sleep -Seconds 20
  $tor = Join-Path $swd 'Open Movie Night.torrent'
  Get-Content "$Out\$Pre-swarm-out.txt" | Select-Object -First 5 | Out-File "$Out\$Pre-swarm-head.txt"
  if (Test-Path $tor) {
    $dl = Join-Path $env:RUNNER_TEMP "tdl-$Pre"; New-Item -ItemType Directory -Force $dl | Out-Null
    & $Cli torrent-info $tor 2>&1 | Out-File "$Out\$Pre-torrent-info.txt"
    & $Cli torrent-get $tor -o $dl --seconds 60 2>&1 | Out-File "$Out\$Pre-torrent-get-cli.txt"
    Get-ChildItem $dl -Recurse -File -ErrorAction SilentlyContinue | Select-Object FullName,Length | Out-File "$Out\$Pre-torrent-files.txt"
    Start-App
    $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2
    & $Exe $tor; Start-Sleep -Seconds 6; Full 'torrent-1-add'
    $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 15; Full 'torrent-2'; Start-Sleep -Seconds 20; Full 'torrent-3'
    Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue
  } else { 'swarm produced no torrent file' | Out-File "$Out\$Pre-torrent-files.txt" }
  Stop-Process -Id $sp.Id -Force -ErrorAction SilentlyContinue
} else { 'swarm.exe not built' | Out-File "$Out\$Pre-torrent-files.txt" }
KillApp
