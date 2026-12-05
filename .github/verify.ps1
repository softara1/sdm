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
$env:MDM_DATA_DIR = $data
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
$srv = Join-Path $env:RUNNER_TEMP "srv-$Pre"
New-Item -ItemType Directory -Force "$srv\sub" | Out-Null
'SDM test document' | Out-File "$srv\note.txt"
'%PDF-1.1 test' | Out-File "$srv\doc.pdf"
Copy-Item $Cli "$srv\tool.exe"
Compress-Archive -Path "$srv\note.txt" -DestinationPath "$srv\pack.zip" -Force
& ffmpeg -y -f lavfi -i "sine=frequency=440:duration=3" -codec:a libmp3lame -q:a 6 "$srv\tone.mp3" 2>$null
& ffmpeg -y -f lavfi -i "testsrc=duration=3:size=320x240:rate=10" -pix_fmt yuv420p "$srv\clip.mp4" 2>$null
'custom type content' | Out-File "$srv\sample.xzt"
$py = Start-Process python -ArgumentList '-m','http.server','8123','--directory',$srv -PassThru -WindowStyle Hidden
Start-Sleep -Seconds 3

# ---- phase 1: engine-level downloads via the CLI (deterministic, logged) ----
function CliGet($tag,$url,$file) {
  $o = Join-Path $dl $file
  & $Cli get $url -o $o --json 2>&1 | Out-File "$Out\$Pre-cli-$tag.txt"
  if (Test-Path $o) { Log "cli-$tag OK $((Get-Item $o).Length) bytes" } else { Log "cli-$tag FAIL" }
}
CliGet 'local-zip'  'http://127.0.0.1:8123/pack.zip'  'pack.zip'
CliGet 'local-exe'  'http://127.0.0.1:8123/tool.exe'  'tool.exe'
CliGet 'local-pdf'  'http://127.0.0.1:8123/doc.pdf'   'doc.pdf'
CliGet 'local-mp3'  'http://127.0.0.1:8123/tone.mp3'  'tone.mp3'
CliGet 'local-mp4'  'http://127.0.0.1:8123/clip.mp4'  'clip.mp4'
CliGet 'ext-txt'    'https://raw.githubusercontent.com/softara1/munazzil/main/LICENSE' 'LICENSE.txt'
CliGet 'ext-pdf'    'https://www.w3.org/WAI/ER/tests/xhtml/testfiles/resources/pdf/dummy.pdf' 'dummy.pdf'
CliGet 'ext-exe'    'https://www.7-zip.org/a/7zr.exe' '7zr.exe'
CliGet 'ext-mp3'    'https://www.soundhelix.com/examples/mp3/SoundHelix-Song-1.mp3' 'soundhelix.mp3'
CliGet 'error-dead' 'http://127.0.0.1:9/dead.bin'     'dead.bin'

# ---- phase 2: video (YouTube expected blocked on datacenter; exact error recorded) ----
& $Cli install-ytdlp --json 2>&1 | Out-File "$Out\$Pre-ytdlp-install.txt"
& $Cli video-info 'https://www.youtube.com/watch?v=aqz-KE-bpKQ' --json 2>&1 | Out-File "$Out\$Pre-video-yt.txt"
if (Select-String -Path "$Out\$Pre-video-yt.txt" -Pattern '"error"' -Quiet) { Log 'video-youtube BLOCKED/FAIL (see txt)' } else { Log 'video-youtube info OK' }
& $Cli video-info 'https://commons.wikimedia.org/wiki/File:Big_Buck_Bunny_4K.webm' --json 2>&1 | Out-File "$Out\$Pre-video-commons.txt"
if (Select-String -Path "$Out\$Pre-video-commons.txt" -Pattern '"error"' -Quiet) { Log 'video-commons FAIL (see txt)' } else { Log 'video-commons info OK' }

# ---- phase 3: GUI downloads through the app window ----
Start-App
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2
function GuiDownload($tag,$url) {
  & $Exe /show addurl
  Start-Sleep -Seconds 3
  $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1
  $ws.SendKeys($url); Start-Sleep -Seconds 1
  Snap "$tag-1-addurl"
  $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 5
  Snap "$tag-2-info"
  $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 6
  Snap "$tag-3-progress"
}
GuiDownload 'gui-zip' 'http://127.0.0.1:8123/pack.zip'
Start-Sleep -Seconds 4; Snap 'gui-zip-4-done'
GuiDownload 'gui-exe' 'http://127.0.0.1:8123/tool.exe'
Start-Sleep -Seconds 4; Snap 'gui-exe-4-done'
GuiDownload 'gui-mp3' 'http://127.0.0.1:8123/tone.mp3'
Start-Sleep -Seconds 4; Snap 'gui-mp3-4-done'
# error dialog with our title/icon
GuiDownload 'gui-err' 'http://127.0.0.1:9/dead.bin'
Start-Sleep -Seconds 5; Snap 'gui-err-4-dialog'
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1

# ---- phase 4: add a new file type (XZT) in Options, then download with it ----
& $Exe /show options:types
Start-Sleep -Seconds 4
$ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1
Snap 'types-1-before'
# click into the file-types list box, go to its end, append XZT
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class Mouse2 { [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y); [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint dx,uint dy,uint d,UIntPtr e); }'
[Mouse2]::SetCursorPos(430,300) | Out-Null; [Mouse2]::mouse_event(2,0,0,0,[UIntPtr]::Zero); [Mouse2]::mouse_event(4,0,0,0,[UIntPtr]::Zero)
Start-Sleep -Milliseconds 800
$ws.SendKeys('{END}'); Start-Sleep -Milliseconds 400
$ws.SendKeys(' XZT'); Start-Sleep -Milliseconds 500
Snap 'types-2-added'
$ws.SendKeys('{TAB}'); Start-Sleep -Milliseconds 300
$ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 2
Snap 'types-3-closed'
GuiDownload 'gui-xzt' 'http://127.0.0.1:8123/sample.xzt'
Start-Sleep -Seconds 4; Snap 'gui-xzt-4-done'

# ---- phase 5: About with the support row, then click it ----
& $Exe /show about
Start-Sleep -Seconds 3
$ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1
Snap 'about-1'
Get-Process msedge,chrome,firefox -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
# support row sits at the foot of About: click low-center of the dialog
[Mouse2]::SetCursorPos(512,430) | Out-Null; [Mouse2]::mouse_event(2,0,0,0,[UIntPtr]::Zero); [Mouse2]::mouse_event(4,0,0,0,[UIntPtr]::Zero)
Start-Sleep -Seconds 6
Snap 'about-2-after-click'
$titles = (Get-Process msedge,chrome,firefox,iexplore -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowTitle -ne '' } | ForEach-Object { $_.MainWindowTitle }) -join ' | '
Log "about support click browser titles=[$titles]"
Snap '99-main-end'
Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue
Stop-Process -Id $py.Id -Force -ErrorAction SilentlyContinue
KillApp
$script:log | Out-File "$Out\$Pre-results.txt"
Get-ChildItem $dl | Select-Object Name,Length | Out-File "$Out\$Pre-downloaded.txt"
