param([string]$Exe,[string]$Cli,[string]$Pre,[string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class WinApi { [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int c); }'
New-Item -ItemType Directory -Force $Out | Out-Null
$ws = New-Object -ComObject WScript.Shell
$script:p = $null
$script:log = @()
function Log($m) { $script:log += $m; "$Pre : $m" }
function Hide-Term { Get-Process msedge,msedgewebview2 -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Get-Process WindowsTerminal,OpenConsole -ErrorAction SilentlyContinue | ForEach-Object { if ($_.MainWindowHandle -ne 0) { [WinApi]::ShowWindow($_.MainWindowHandle, 6) | Out-Null } } }
function KillApp { Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.ProcessName -match '^(sdm|mdm|yt-dlp|ffmpeg)' -and $_.ProcessName -ne 'ffmpegrec' } | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 2 }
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


Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class FW2 { [StructLayout(LayoutKind.Sequential)] public struct R { public int L,T,Rt,B; } [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow(); [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out R r); [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y); [DllImport("user32.dll")] public static extern void mouse_event(int f,int x,int y,int d,int e); }'
function Fg(){ $r = New-Object FW2+R; [FW2]::GetWindowRect([FW2]::GetForegroundWindow(), [ref]$r) | Out-Null; $r }
function Click($x,$y){ [FW2]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; [FW2]::mouse_event(2,0,0,0,0); [FW2]::mouse_event(4,0,0,0,0); Start-Sleep -Seconds 1 }
function SnapFg($n){ Start-Sleep -Milliseconds 700; $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size)
  $r = Fg; $x=[Math]::Max(0,$r.L); $y=[Math]::Max(0,$r.T); $w=[Math]::Min($b.Width,$r.Rt)-$x; $h=[Math]::Min($b.Height,$r.B)-$y
  if ($w -gt 150 -and $h -gt 100) { $c=$im.Clone((New-Object System.Drawing.Rectangle($x,$y,$w,$h)),$im.PixelFormat); $c.Save("$Out/$Pre-$n.png"); $c.Dispose() } else { $im.Save("$Out/$Pre-$n-FULL.png") }
  $g.Dispose(); $im.Dispose() }
$log = @()
function L($m){ $script:log += $m; $m; $m | Out-File "$Out\$Pre-result.txt" -Append }
# layout as installed: exe, host, extension\chromium, extension\sdm-firefox.xpi, STEPS
$rel = Split-Path $Exe
$host_ = Join-Path $rel 'sdm-nmhost.exe'
$extsrc = (Resolve-Path (Join-Path $rel '..\extension')).Path
New-Item -ItemType Directory -Force "$rel\extension" | Out-Null
Copy-Item "$extsrc\chromium" "$rel\extension\chromium" -Recurse -Force
Copy-Item "$extsrc\sdm-firefox.xpi" "$rel\extension\" -Force
Copy-Item (Join-Path $PSScriptRoot '..\sdm\tools\installer\ext-steps-en.txt') "$rel\extension\STEPS-en.txt" -Force
Copy-Item (Join-Path $PSScriptRoot '..\sdm\tools\installer\ext-steps-ar.txt') "$rel\extension\STEPS-ar.txt" -Force
& $host_ --register 2>&1 | Out-File "$Out\$Pre-register.txt"
reg query "HKCU\Software\Google\Chrome\NativeMessagingHosts" /s 2>&1 | Out-File "$Out\$Pre-reg-chrome.txt"
Get-Content "$rel\extension\chromium\manifest.json" -Raw | Out-File "$Out\$Pre-manifest.json"
Get-ChildItem "$env:LOCALAPPDATA\*" -Recurse -Filter "com.softara.sdm.host*.json" -ErrorAction SilentlyContinue | ForEach-Object { $_.FullName; Get-Content $_.FullName -Raw } | Out-File "$Out\$Pre-hostmanifest.txt"
# local files to download
$srv = Join-Path $env:RUNNER_TEMP "srv-$Pre"; New-Item -ItemType Directory -Force $srv | Out-Null
Copy-Item (Join-Path $PSScriptRoot 'test\*') $srv -Force
$fs = [System.IO.File]::Create("$srv\catch-me.bin"); $fs.SetLength(3MB); $fs.Close()
@'
import http.server, os, sys
os.chdir(sys.argv[1]); http.server.ThreadingHTTPServer(('127.0.0.1',8123),http.server.SimpleHTTPRequestHandler).serve_forever()
'@ | Out-File "$env:RUNNER_TEMP\srv.py" -Encoding ascii
$py = Start-Process python -ArgumentList "$env:RUNNER_TEMP\srv.py",$srv -PassThru -WindowStyle Hidden
Start-Sleep -Seconds 3
Start-App
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2
# 1 the dialog and "Show me how" on the Chrome row
& $Exe /show extension; Start-Sleep -Seconds 3; $ws.AppActivate($script:p.Id) | Out-Null; SnapFg 'dialog'
$r = Fg; $bx = if ($lang -eq 'ar') { $r.L + 85 } else { $r.Rt - 85 }
Click $bx ($r.T + 100); Start-Sleep -Seconds 6; SnapFg 'after-show-me-how'
$b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out/$Pre-after-show-me-how-FULL.png"); $g.Dispose(); $im.Dispose()
Get-Process | Where-Object { $_.MainWindowTitle } | Select-Object ProcessName,MainWindowTitle | Out-File "$Out\$Pre-windows-after-click.txt"
Get-Process chrome,msedge,notepad,explorer -ErrorAction SilentlyContinue | Where-Object { $_.ProcessName -ne 'explorer' } | Stop-Process -Force -ErrorAction SilentlyContinue
# 2 catch a download from each Chromium browser with OUR extension loaded unpacked
$chrome = 'C:\Program Files\Google\Chrome\Application\chrome.exe'
try {
  $lk = Invoke-RestMethod 'https://googlechromelabs.github.io/chrome-for-testing/last-known-good-versions-with-downloads.json'
  $u = ($lk.channels.Stable.downloads.chrome | Where-Object platform -eq 'win64').url
  Invoke-WebRequest $u -OutFile "$env:RUNNER_TEMP\cft.zip"; Expand-Archive "$env:RUNNER_TEMP\cft.zip" "$env:RUNNER_TEMP\cft" -Force
  $chrome = (Get-ChildItem "$env:RUNNER_TEMP\cft" -Recurse -Filter chrome.exe | Select-Object -First 1).FullName
  L "chrome : Chrome for Testing $($lk.channels.Stable.version) (branded Chrome 137+ ignores --load-extension)"
} catch { L "chrome for testing download failed: $_" }
$edge = 'C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe'
foreach ($br in @(@('chrome',$chrome),@('edge',$edge))) {
  $name=$br[0]; $exep=$br[1]
  if (-not (Test-Path $exep)) { L "$name : browser not found"; continue }
  Get-Process chrome,msedge -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
  $ud = Join-Path $env:RUNNER_TEMP "ud-$name-$Pre"; Remove-Item $ud -Recurse -Force -ErrorAction SilentlyContinue
  $args_ = @("--user-data-dir=$ud","--no-first-run","--no-default-browser-check","--disable-features=DisableLoadExtensionCommandLineSwitch","--load-extension=$rel\extension\chromium","--new-window","http://127.0.0.1:8123/catch-me.bin")
  Start-Process $exep -ArgumentList $args_
  Start-Sleep -Seconds 15
  SnapFg "$name-after-download-link"
  $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 2; SnapFg "$name-sdm-side"
  Get-Process | Where-Object { $_.MainWindowTitle } | Select-Object ProcessName,MainWindowTitle | Out-File "$Out\$Pre-windows-$name.txt"
  $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out/$Pre-$name-FULL.png"); $g.Dispose(); $im.Dispose()
  $dlgs = Get-Process sdm -ErrorAction SilentlyContinue | ForEach-Object { $_.MainWindowTitle }
  $seen = Get-ChildItem $data -Filter extension-seen -ErrorAction SilentlyContinue | ForEach-Object { Get-Content $_.FullName -Raw }
  L "$name : extension-seen file in SDM data folder: [$seen]"
  L "$name : SDM windows after the browser opened the file: $($dlgs -join ' | ')"
  Get-Process chrome,msedge -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
}

# 3 our extension as the browser shows it: extensions page, popup page, context menu
function SnapRect($n,$L,$T,$W,$H){ $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $x=[Math]::Max(0,$L);$y=[Math]::Max(0,$T);$w=[Math]::Min($b.Width-$x,$W);$h=[Math]::Min($b.Height-$y,$H); $c=$im.Clone((New-Object System.Drawing.Rectangle($x,$y,$w,$h)),$im.PixelFormat); $c.Save("$Out/$Pre-$n.png"); $c.Dispose();$g.Dispose();$im.Dispose() }
$extid='pmneafheldfcmgldmoofehmlghhgfnjl'
foreach ($br in @(@('chrome',$chrome,'chrome://extensions/?id='+$extid),@('edge',$edge,'edge://extensions/?id='+$extid))) {
  $name=$br[0]; $exep=$br[1]; if (-not (Test-Path $exep)) { continue }
  Get-Process chrome,msedge -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
  $ud = Join-Path $env:RUNNER_TEMP "ud2-$name-$Pre"; Remove-Item $ud -Recurse -Force -ErrorAction SilentlyContinue
  Start-Process $exep -ArgumentList @("--user-data-dir=$ud","--no-first-run","--no-default-browser-check","--disable-features=DisableLoadExtensionCommandLineSwitch","--load-extension=$rel\extension\chromium","--window-position=0,0","--window-size=1100,750",$br[2])
  Start-Sleep -Seconds 12
  $ws.AppActivate("New Tab") | Out-Null; Start-Sleep -Seconds 1
  $ws.SendKeys('^l'); Start-Sleep -Milliseconds 700; $ws.SendKeys(($br[2] -replace '\?id=.*','') + '{ENTER}'); Start-Sleep -Seconds 5; SnapFg "$name-ext-list"
  $ws.SendKeys('^l'); Start-Sleep -Milliseconds 700; $ws.SendKeys($br[2] + '{ENTER}'); Start-Sleep -Seconds 5; SnapFg "$name-ext-details"
  Start-Process $exep -ArgumentList @("--user-data-dir=$ud","chrome-extension://$extid/popup.html"); Start-Sleep -Seconds 6; SnapFg "$name-ext-popup-page"
  Start-Process $exep -ArgumentList @("--user-data-dir=$ud","http://127.0.0.1:8123/"); Start-Sleep -Seconds 6
  $r=Fg; Click ($r.L+120) ($r.T+170)
  [FW2]::mouse_event(8,0,0,0,0); [FW2]::mouse_event(16,0,0,0,0); Start-Sleep -Seconds 2
  SnapRect "$name-context-menu" $r.L $r.T ($r.Rt-$r.L) ($r.B-$r.T)
  Start-Process $exep -ArgumentList @("--user-data-dir=$ud","http://127.0.0.1:8123/video.html"); Start-Sleep -Seconds 25
  $ws.SendKeys('{ESC}'); Start-Sleep 1; $r=Fg; Click ($r.L+420) ($r.T+330); Start-Sleep 2; Click ($r.L+420) ($r.T+330)
  foreach ($d in 0..6) { [FW2]::SetCursorPos($r.L+300+$d*20,$r.T+260+$d*10) | Out-Null; Start-Sleep -Milliseconds 400 }
  SnapRect "$name-youtube-button" $r.L $r.T ($r.Rt-$r.L) ($r.B-$r.T)
  foreach ($d in 0..6) { [FW2]::SetCursorPos($r.L+450-$d*15,$r.T+300-$d*5) | Out-Null; Start-Sleep -Milliseconds 500 }
  SnapRect "$name-youtube-button2" $r.L $r.T ($r.Rt-$r.L) ($r.B-$r.T)
  Get-Process chrome,msedge -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
}
# Firefox Developer Edition (release Firefox refuses unsigned add-ons)
choco install firefox-dev --pre -y --no-progress 2>&1 | Select-Object -Last 3 | Out-File "$Out\$Pre-ffinstall.txt"
$ff = (Get-ChildItem 'C:\Program Files\Firefox Developer Edition\firefox.exe' -ErrorAction SilentlyContinue | Select-Object -First 1).FullName
if ($ff) {
  $prof = Join-Path $env:RUNNER_TEMP "ffp-$Pre"; New-Item -ItemType Directory -Force $prof | Out-Null
  @'
user_pref("xpinstall.signatures.required", false);
user_pref("extensions.autoDisableScopes", 0);
user_pref("extensions.enabledScopes", 15);
user_pref("browser.aboutwelcome.enabled", false);
user_pref("browser.shell.checkDefaultBrowser", false);
user_pref("datareporting.policy.dataSubmissionPolicyBypassNotification", true);
user_pref("browser.startup.homepage_override.mstone", "ignore");
user_pref("startup.homepage_welcome_url", "");
user_pref("browser.download.useDownloadDir", true);
user_pref("browser.download.folderList", 1);
'@ | Out-File "$prof\user.js" -Encoding ascii
  New-Item -ItemType Directory -Force "$prof\extensions" | Out-Null
  Copy-Item "$rel\extension\sdm-firefox.xpi" "$prof\extensions\integration@sdm.softara.xpi" -Force
  Start-Process $ff -ArgumentList @('-profile',$prof,'-no-remote','about:debugging#/runtime/this-firefox'); Start-Sleep -Seconds 20
  $ws.SendKeys('^{-}'); Start-Sleep -Milliseconds 400; $ws.SendKeys('^{-}'); Start-Sleep -Milliseconds 400; $ws.SendKeys('^{-}'); Start-Sleep -Seconds 2; SnapFg 'firefox-debugging'
  Start-Process $ff -ArgumentList @('-profile',$prof,'-no-remote','http://127.0.0.1:8123/catch-me.bin'); Start-Sleep -Seconds 12; SnapFg 'firefox-after-download-link'
  $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 2; SnapFg 'firefox-sdm-side'
  $seen = Get-ChildItem $data -Filter extension-seen -ErrorAction SilentlyContinue | ForEach-Object { Get-Content $_.FullName -Raw }
  L "firefox : extension-seen file: [$seen]"
  Get-Process firefox -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
} else { L 'firefox : Developer Edition not available on the runner' }
& $Exe /show options:test; Start-Sleep -Seconds 4; $ws.AppActivate($script:p.Id) | Out-Null; SnapFg 'options-test-integration'
Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue
Stop-Process -Id $py.Id -Force -ErrorAction SilentlyContinue
KillApp

# rev: trigger extcatch for the video-capture proof run (2026-12-06)
