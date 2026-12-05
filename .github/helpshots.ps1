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
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class FW { [StructLayout(LayoutKind.Sequential)] public struct R { public int L,T,Rt,B; } [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow(); [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out R r); }'
function Snap($n){ Hide-Term; try { if ($script:p -and -not $script:p.HasExited) { $ws.AppActivate($script:p.Id) | Out-Null } } catch {}; Start-Sleep -Milliseconds 700
  $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size)
  $im.Save("$Out/$Pre-$n-full.png")
  $r = New-Object FW+R; [FW]::GetWindowRect([FW]::GetForegroundWindow(), [ref]$r) | Out-Null
  $x=[Math]::Max(0,$r.L); $y=[Math]::Max(0,$r.T); $w=[Math]::Min($b.Width,$r.Rt)-$x; $h=[Math]::Min($b.Height,$r.B)-$y
  if ($w -gt 200 -and $h -gt 120) { $c=$im.Clone((New-Object System.Drawing.Rectangle($x,$y,$w,$h)),$im.PixelFormat); $c.Save("$Out/$Pre-$n.png"); $c.Dispose() } else { $im.Save("$Out/$Pre-$n.png") }
  $g.Dispose(); $im.Dispose() }
function Show($key,$spec,$wait=4){ & $Exe /show $spec; Start-Sleep -Seconds $wait; $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1; Snap $key; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1 }
$srv = Join-Path $env:RUNNER_TEMP "srv-$Pre"; New-Item -ItemType Directory -Force $srv | Out-Null
'SDM test document' | Out-File "$srv\note.txt"
Compress-Archive -Path "$srv\note.txt" -DestinationPath "$srv\pack.zip" -Force
$fs = [System.IO.File]::Create("$srv\big.bin"); $fs.SetLength(60MB); $fs.Close()
@'
import http.server, os, time, sys
class H(http.server.SimpleHTTPRequestHandler):
    def copyfile(self, s, d):
        n = 0
        while True:
            b = s.read(32768)
            if not b: break
            try: d.write(b); d.flush()
            except Exception: break
            time.sleep(0.05 if self.path.endswith('big.bin') else 0)
os.chdir(sys.argv[1]); http.server.ThreadingHTTPServer(('127.0.0.1',8123),H).serve_forever()
'@ | Out-File "$env:RUNNER_TEMP\slow.py" -Encoding ascii
$py = Start-Process python -ArgumentList "$env:RUNNER_TEMP\slow.py",$srv -PassThru -WindowStyle Hidden
Start-Sleep -Seconds 3
Start-App
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2
# downloads for the list
foreach ($u in 'pack.zip','note.txt') { & $Cli get "http://127.0.0.1:8123/$u" -o (Join-Path $env:RUNNER_TEMP "dl-$u") --json | Out-Null }
Start-Sleep -Seconds 2
Snap 'main-window'
# add-url with a link typed, then file info, then progress (slow file)
& $Exe /show addurl; Start-Sleep -Seconds 3; $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1
$ws.SendKeys('http://127.0.0.1:8123/big.bin'); Start-Sleep -Seconds 1; Snap 'add-url'
$ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 5; Snap 'download-file-info'
$ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 6; Snap 'progress'
Start-Sleep -Seconds 2; Snap 'main-with-download'
foreach ($pair in @(
 @('batch','batch'),@('find','find'),@('scheduler','scheduler'),@('about-updates','updates'),@('category-properties','category'),
 @('torrent-settings','torrent-settings'),@('rss-feeds','rss'),@('video-lookup','video-page'),@('video-helpers','video-helpers'),
 @('video-subtitles','video-subs'),@('video-qualities','video-adaptive'),@('video-playlist','video-playlist'),@('language-picker','language'),
 @('first-helpers','helpers'),@('tell-friend','tell-friend'),@('shortcuts','shortcuts'),@('extension-window','extension'),@('about','about'),
 @('options-general','options'),@('options-file-types','options:types'),@('options-save-to','options:saveto'),@('options-downloads','options:downloads'),
 @('options-connection','options:connection'),@('options-proxy','options:proxy'),@('options-logins','options:logins'),@('options-accounts','options:accounts'),
 @('options-sounds','options:sounds'),@('options-regional','options:regional'),@('options-archives','options:archives'),@('options-remote','options:remote'),
 @('download-panels','options:panels'),@('test-integration','options:test'),@('remote-phone','options:pair'))) { Show $pair[0] $pair[1] }
Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue
Stop-Process -Id $py.Id -Force -ErrorAction SilentlyContinue
KillApp
