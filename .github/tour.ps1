param([string]$Exe,[string]$Pre,[string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class WinApi { [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int c); }'
New-Item -ItemType Directory -Force $Out | Out-Null
$ws = New-Object -ComObject WScript.Shell
$script:p = $null
function Hide-Term { Get-Process msedge,msedgewebview2 -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Get-Process WindowsTerminal,OpenConsole -ErrorAction SilentlyContinue | ForEach-Object { if ($_.MainWindowHandle -ne 0) { [WinApi]::ShowWindow($_.MainWindowHandle, 6) | Out-Null } } }
function KillApp { Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.ProcessName -match '^(sdm|munazzil|misterdownloadmanager|mdm|yt-dlp|ffmpeg)' -and $_.ProcessName -ne 'ffmpegrec' } | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 2 }
function Snap($n){ Hide-Term; try { if ($script:p -and -not $script:p.HasExited) { $ws.AppActivate($script:p.Id) | Out-Null } } catch {}; Start-Sleep -Milliseconds 500; $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out/$Pre-$n.png"); $g.Dispose(); $im.Dispose() }
function Start-App { $script:p = Start-Process -FilePath $Exe -PassThru; Start-Sleep -Seconds 8; Hide-Term; $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1 }
function Ensure-App { if ($script:p.HasExited) { Start-App; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1 } }
$data = Join-Path $env:RUNNER_TEMP "data-$Pre"
Remove-Item $data -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory -Force $data | Out-Null
$env:MDM_DATA_DIR = $data
KillApp
$lang = if ($Pre -like '*ar') { 'ar' } else { 'en' }
$mn = if ($lang -eq 'ar') { @{video='ف';opt='خ'} } else { @{video='v';opt='o'} }
$key = if ($lang -eq 'ar') { @{t='ا';f='م';d='ل';v='ع';h='ت'} } else { @{t='t';f='f';d='d';v='v';h='h'} }
function AltMenu($k) { if ($k -eq $key['t']) { $ws.SendKeys("%$($key['f'])"); Start-Sleep -Milliseconds 600; $ws.SendKeys($(if ($lang -eq 'ar') { '{RIGHT}' } else { '{LEFT}' })) } else { $ws.SendKeys("%$k") } }
if ($lang -eq 'ar') {
  Start-App; Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 3
  foreach ($f in Get-ChildItem $data -Recurse -File -Filter *.json) { $t = Get-Content $f.FullName -Raw
    if ($t -match '"language_asked"') { $j = $t | ConvertFrom-Json
      $j.settings | Add-Member -NotePropertyName language -NotePropertyValue 'ar' -Force
      $j.settings | Add-Member -NotePropertyName language_asked -NotePropertyValue $true -Force
      $j | ConvertTo-Json -Depth 50 | Set-Content $f.FullName -Encoding UTF8 } }
}
# --- video recording of the whole run ---
$rec = $null
if (Get-Command ffmpeg -ErrorAction SilentlyContinue) {
  $rec = Start-Process ffmpeg -ArgumentList '-y','-f','gdigrab','-framerate','4','-i','desktop','-vf','scale=1280:-2','-c:v','libx264','-preset','veryfast','-crf','32','-pix_fmt','yuv420p','-movflags','frag_keyframe+empty_moov',"$Out/$Pre-run.mp4" -PassThru -WindowStyle Hidden
  Start-Sleep -Seconds 3
}
Start-App
Snap '01-start'
# first-run dialogs (browser integration, video helpers): shown, then closed with Esc
Snap '02-after-start'
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 3; Snap '03-after-esc1'
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 3; Snap '04-after-esc2'
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; Ensure-App
Snap '05-main'
# helpers dialog via Tasks > Download video from a page (installs yt-dlp and ffmpeg when asked)
AltMenu $key['t']; Start-Sleep -Seconds 1; $ws.SendKeys($mn.video); Start-Sleep -Seconds 3
Snap '06-helpers-start'
$ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 2; Snap '07-helpers-step2'
$ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 3; Snap '08-helpers-downloading'
foreach ($i in 1..10) { Start-Sleep -Seconds 12; Snap "09-helpers-wait$i" }
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; Ensure-App
# --- every menu, item by item (highlight), then each item's submenu ---
foreach ($m in 't','f','d','v','h') {
  $k = $key[$m]
  Ensure-App
  AltMenu $k; Start-Sleep -Seconds 1; Snap "menu-$m-00"
  foreach ($i in 1..22) { $ws.SendKeys('{DOWN}'); Start-Sleep -Milliseconds 400; Snap ("menu-$m-{0:D2}" -f $i) }
  $ws.SendKeys('{ESC}{ESC}'); Start-Sleep -Seconds 1
  # submenu pass
  $open = if ($lang -eq 'ar') { '{LEFT}' } else { '{RIGHT}' }
  foreach ($i in 1..22) {
    Ensure-App
    AltMenu $k; Start-Sleep -Milliseconds 700
    $ws.SendKeys(('{DOWN}' * $i)); Start-Sleep -Milliseconds 400
    $ws.SendKeys($open); Start-Sleep -Milliseconds 700
    Snap ("sub-$m-{0:D2}" -f $i)
    $ws.SendKeys('{ESC}{ESC}{ESC}'); Start-Sleep -Milliseconds 500
  }
}
# --- every window: activate each menu item (not View, not Exit-type items that quit: app restarts if closed) ---
foreach ($m in 't','f','d','h') {
  $k = $key[$m]
  foreach ($i in 1..16) {
    Ensure-App
    $ws.SendKeys('{ESC}'); Start-Sleep -Milliseconds 300
    AltMenu $k; Start-Sleep -Milliseconds 700
    $ws.SendKeys(('{DOWN}' * $i)); Start-Sleep -Milliseconds 300
    $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 2
    Snap ("win-$m-{0:D2}" -f $i)
    $ws.SendKeys('{ESC}'); Start-Sleep -Milliseconds 800; $ws.SendKeys('{ESC}'); Start-Sleep -Milliseconds 800; $ws.SendKeys('{ESC}'); Start-Sleep -Milliseconds 500
  }
}
Ensure-App

# --- View: language dialog, themes, interface size ---
Ensure-App
AltMenu $key['v']; Start-Sleep -Milliseconds 700; $ws.SendKeys('{DOWN}' * 11); Start-Sleep -Milliseconds 400; $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 3
Snap 'lang-01'
foreach ($i in 2..9) { $ws.SendKeys('{PGDN}'); Start-Sleep -Milliseconds 600; Snap ("lang-{0:D2}" -f $i) }
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1
Ensure-App
foreach ($n in 0..5) {
  Ensure-App
  AltMenu $key['v']; Start-Sleep -Milliseconds 700; $ws.SendKeys('{DOWN}' * 7); Start-Sleep -Milliseconds 400
  $open = if ($lang -eq 'ar') { '{LEFT}' } else { '{RIGHT}' }
  $ws.SendKeys($open); Start-Sleep -Milliseconds 500
  if ($n -gt 0) { $ws.SendKeys('{DOWN}' * $n); Start-Sleep -Milliseconds 300 }
  Snap ("theme-{0:D2}-menu" -f $n)
  $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 2; Snap ("theme-{0:D2}-applied" -f $n)
}
foreach ($n in 0..4) {
  Ensure-App
  AltMenu $key['v']; Start-Sleep -Milliseconds 700; $ws.SendKeys('{DOWN}' * 8); Start-Sleep -Milliseconds 400
  $ws.SendKeys($open); Start-Sleep -Milliseconds 500
  if ($n -gt 0) { $ws.SendKeys('{DOWN}' * $n); Start-Sleep -Milliseconds 300 }
  Snap ("uisize-{0:D2}-menu" -f $n)
  $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 3; Snap ("uisize-{0:D2}-applied" -f $n)
}
# --- settings: every page ---
AltMenu $key['t']; Start-Sleep -Seconds 1; $ws.SendKeys($mn.opt); Start-Sleep -Seconds 3
foreach ($i in 1..12) { Snap ("settings-{0:D2}" -f $i); $ws.SendKeys('^{TAB}'); Start-Sleep -Milliseconds 700 }
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1
# --- real YouTube download: Tasks > Download video from a page ---
Ensure-App
AltMenu $key['t']; Start-Sleep -Seconds 1; $ws.SendKeys($mn.video); Start-Sleep -Seconds 3
Snap 'yt-01-dialog'
Set-Clipboard -Value 'https://www.youtube.com/watch?v=jNQXAC9IVRw'
$ws.SendKeys('^a'); $ws.SendKeys('^v'); Start-Sleep -Seconds 1; Snap 'yt-02-url'
$ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 3
foreach ($i in 1..8) { Snap "yt-03-formats$i"; Start-Sleep -Seconds 5 }
$ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 3; Snap 'yt-04-after-choose'
foreach ($i in 1..12) { Snap "yt-05-progress$i"; Start-Sleep -Seconds 5 }
$ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 3; Snap 'yt-06-after-confirm'
foreach ($i in 1..8) { Snap "yt-07-list$i"; Start-Sleep -Seconds 5 }
Get-ChildItem $env:USERPROFILE\Downloads -Recurse -File -ErrorAction SilentlyContinue | Select-Object FullName,Length | Out-File "$Out/$Pre-downloads.txt"
Get-ChildItem $data -Recurse -File | Select-Object FullName,Length | Out-File "$Out/$Pre-datafiles.txt"
Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue; KillApp
if ($rec) { Stop-Process -Id $rec.Id -Force -ErrorAction SilentlyContinue }

