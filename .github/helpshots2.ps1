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
1..4 | ForEach-Object { "Document $_ of the SDM test pack" * 40 | Out-File "$srv\doc$_.txt" }
Compress-Archive -Path "$srv\doc*.txt","$srv\note.txt" -DestinationPath "$srv\pack.zip" -Force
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

Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class Mouse { [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y); [DllImport("user32.dll")] public static extern void mouse_event(int f,int x,int y,int d,int e); }'
function Click($x,$y,$right=$false){ [Mouse]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; if ($right) { [Mouse]::mouse_event(8,0,0,0,0); [Mouse]::mouse_event(16,0,0,0,0) } else { [Mouse]::mouse_event(2,0,0,0,0); [Mouse]::mouse_event(4,0,0,0,0) }; Start-Sleep -Seconds 1 }
function Esc($n=3){ foreach ($k in 1..$n) { $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1 } }
# 1 first start: the browser offer (and whatever else comes first)
Snap 'first-start-1'; Esc 1; Snap 'first-start-2'; Esc 1; Snap 'first-start-3'; Esc 2
& $Exe /show extension; Start-Sleep -Seconds 3; Snap 'browser-offer'; Esc 1
# 2 downloads for the list
foreach ($u in 'pack.zip','note.txt') { & $Cli get "http://127.0.0.1:8123/$u" -o (Join-Path $env:RUNNER_TEMP "dl-$u") --json | Out-Null }
Start-Sleep -Seconds 3
Snap 'list-columns-main'
Click 700 205 $true; Start-Sleep -Seconds 1; Snap 'list-columns'; Esc 1
Click 118 297; Click 108 297; Start-Sleep -Seconds 1; Snap 'list-categories'; Esc 1
# windows by name
Show 'link-grabber' 'grabber' 5
Show 'speed-limiter' 'speedlimit' 4
Show 'properties' 'properties' 4
Show 'delete-confirm' 'delete' 4
Show 'scheduler' 'scheduler' 4
Show 'view-menu' 'menu:3' 3
Show 'draw-with' 'menu:3:draw' 3
Show 'view-theme-menu' 'menu:3:theme' 3
& $Exe /show batch; Start-Sleep -Seconds 3; $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1
$ws.SendKeys('http://127.0.0.1:8123/doc[1-4].txt'); Start-Sleep -Seconds 2; Snap 'batch-window'; Esc 2
# zip preview: Download File Info for the zip, then the Preview button
& $Exe /show addurl; Start-Sleep -Seconds 3; $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1
$ws.SendKeys('http://127.0.0.1:8123/pack.zip'); Start-Sleep -Seconds 1; $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 6; Snap 'zip-file-info'
$ws.SendKeys('%p'); Start-Sleep -Seconds 4; Snap 'zip-preview'; Esc 3
# complete dialog: a small file, show it when done
& $Exe /show addurl; Start-Sleep -Seconds 3; $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1
$ws.SendKeys('http://127.0.0.1:8123/note.txt'); Start-Sleep -Seconds 1; $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 5; Snap 'catch-file-info'
$ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 1; Snap 'catch-progress'; Start-Sleep -Seconds 3; Snap 'catch-complete'; Esc 2
Show 'catch-file-types' 'options:types' 4
# a download stopped half way: resume properties
& $Exe /show addurl; Start-Sleep -Seconds 3; $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1
$ws.SendKeys('http://127.0.0.1:8123/big.bin'); Start-Sleep -Seconds 1; $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 5; $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 5; Snap 'progress-running'
Stop-Process -Id $py.Id -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 8; Snap 'progress-broken'; Esc 3
& $Exe /show properties; Start-Sleep -Seconds 4; Snap 'resume-properties'; Esc 2
# themes
foreach ($t in 'classic','native','high-contrast','metro','adwaita','breeze','luna','aero','aqua') { & $Exe /show "theme:$t"; Start-Sleep -Seconds 3; Snap "theme-$t" }
& $Exe /show theme:classic; Start-Sleep -Seconds 2
Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue; KillApp
# torrent through the local swarm
$sw = Join-Path (Split-Path $Exe) 'examples\swarm.exe'
if (Test-Path $sw) {
  $swd = Join-Path $env:RUNNER_TEMP 'swarm'
  $sp = Start-Process -FilePath $sw -ArgumentList $swd,'40','2','6969','lsd','64' -PassThru -RedirectStandardOutput "$Out\$Pre-swarm-out.txt" -WindowStyle Hidden
  Start-Sleep -Seconds 20
  $tor = Join-Path $swd 'Open Movie Night.torrent'
  if (Test-Path $tor) {
    Start-App; Esc 3
    & $Exe $tor; Start-Sleep -Seconds 6; Snap 'torrent-add'
    $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 10
    & $Exe /show progress:files; Start-Sleep -Seconds 4; Snap 'torrent-files'
    & $Exe /show progress:pieces; Start-Sleep -Seconds 3; Snap 'torrent-pieces'
    & $Exe /show progress:peers; Start-Sleep -Seconds 3; Snap 'torrent-peers'
    Snap 'torrent-main'
  } else { 'no torrent file' | Out-File "$Out\$Pre-torrent-note.txt" }
  Stop-Process -Id $sp.Id -Force -ErrorAction SilentlyContinue
}
KillApp
