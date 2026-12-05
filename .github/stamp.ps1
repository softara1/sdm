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


function Snap($n){ Hide-Term; try { if ($script:p -and -not $script:p.HasExited) { $ws.AppActivate($script:p.Id) | Out-Null } } catch {}; Start-Sleep -Milliseconds 700
  $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size)
  $im.Save("$Out/$Pre-$n-full.png")
  $r = New-Object FW+R; [FW]::GetWindowRect([FW]::GetForegroundWindow(), [ref]$r) | Out-Null
  $x=[Math]::Max(0,$r.L); $y=[Math]::Max(0,$r.T); $w=[Math]::Min($b.Width,$r.Rt)-$x; $h=[Math]::Min($b.Height,$r.B)-$y
  if ($w -gt 200 -and $h -gt 120) { $c=$im.Clone((New-Object System.Drawing.Rectangle($x,$y,$w,$h)),$im.PixelFormat); $c.Save("$Out/$Pre-$n.png"); $c.Dispose() } else { $im.Save("$Out/$Pre-$n.png") }
  $g.Dispose(); $im.Dispose() }
function Show($key,$spec,$wait=4){ & $Exe /show $spec; Start-Sleep -Seconds $wait; $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1; Snap $key; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1 }
function SetDark($on){ foreach ($f in Get-ChildItem $data -Recurse -File -Filter *.json) { $t = Get-Content $f.FullName -Raw
    if ($t -match '"language_asked"') { $j = $t | ConvertFrom-Json
      $j.settings | Add-Member -NotePropertyName always_dark -NotePropertyValue $on -Force
      $j.settings | Add-Member -NotePropertyName dark_mode_support -NotePropertyValue $on -Force
      $j | ConvertTo-Json -Depth 50 | Set-Content $f.FullName -Encoding UTF8 } } }
foreach ($mode in @('light','dark')) {
  if ($mode -eq 'dark') { SetDark $true } else { SetDark $false }
  Start-App
  $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2
  Snap "empty-$mode"
  Show "about-$mode" 'about' 4
  Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue; KillApp
}
(Get-Item $Exe).Length | Out-File "$Out/$Pre-exe-size.txt"
