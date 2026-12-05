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
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class FW { [StructLayout(LayoutKind.Sequential)] public struct R { public int L,T,Rt,B; } [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow(); [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out R r); [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y); [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint dx,uint dy,uint d,UIntPtr e); }'
function Full($n){ $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out/$Pre-$n.png"); $g.Dispose(); $im.Dispose() }
function Click($x,$y){ [FW]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; [FW]::mouse_event(2,0,0,0,[UIntPtr]::Zero); [FW]::mouse_event(4,0,0,0,[UIntPtr]::Zero) }
$helpLog = Join-Path $env:RUNNER_TEMP "help-$Pre.log"; Remove-Item $helpLog -ErrorAction SilentlyContinue
$env:SDM_HELP_LOG = $helpLog; $env:SDM_TEST_HELP = '1'
Copy-Item (Join-Path (Split-Path $Exe) '..\..\help') (Join-Path (Split-Path $Exe) 'help') -Recurse -Force
Start-App
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2
$tabs = 'general','types','saveto','downloads','connection','proxy','logins','accounts','sounds','regional','archives','remote'
foreach ($t in $tabs) {
  & $Exe /show "options:$t"; Start-Sleep -Seconds 4; $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1
  $r = New-Object FW+R; [FW]::GetWindowRect([FW]::GetForegroundWindow(), [ref]$r) | Out-Null
  Full "opt-$t-before"
  $x = if ($lang -eq 'ar') { $r.L + 44 } else { $r.Rt - 46 }
  Click $x ($r.B - 20)
  Start-Sleep -Seconds 6
  Full "opt-$t-help"
  Get-Process msedge,msedgewebview2,chrome,firefox -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
  Start-Sleep -Seconds 1; $ws.AppActivate($script:p.Id) | Out-Null; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1
}
# Scheduler window: its Help button (Alt+H)
& $Exe /show scheduler; Start-Sleep -Seconds 4; $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1
Full 'sched-before'; $ws.SendKeys('%h'); Start-Sleep -Seconds 6; Full 'sched-help'
Get-Process msedge,msedgewebview2,chrome,firefox -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
# Extension window: its guide button
& $Exe /show extension; Start-Sleep -Seconds 4; $ws.AppActivate($script:p.Id) | Out-Null; Full 'ext-window'
Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue
if (Test-Path $helpLog) { Copy-Item $helpLog "$Out/$Pre-help-targets.txt" }
KillApp
