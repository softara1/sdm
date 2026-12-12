param([string]$Exe, [string]$Output, [switch]$PrivateLog)
$ErrorActionPreference = 'Stop'
$exe = (Resolve-Path $Exe).Path
[Console]::OutputEncoding = [Text.Encoding]::UTF8
Add-Type -AssemblyName System.Windows.Forms,System.Drawing,UIAutomationClient,UIAutomationTypes
Add-Type @'
using System;
using System.Runtime.InteropServices;
public static class SmokeWin {
 [StructLayout(LayoutKind.Sequential)] public struct Point { public int X,Y; }
 [StructLayout(LayoutKind.Sequential)] public struct Rect { public int Left,Top,Right,Bottom; }
 [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
 [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr w, out Rect rc);
 [DllImport("user32.dll")] public static extern bool ClientToScreen(IntPtr w,ref Point p);
 [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr w,int x,int y,int width,int height,bool draw);
 [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr w);
 [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
 [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y);
 [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint x,uint y,uint d,UIntPtr e);
}
'@
function Require([bool]$Value,[string]$Name) { if (!$Value) { throw $Name } }
[SmokeWin]::SetProcessDPIAware() | Out-Null
Require ([Environment]::UserInteractive -and (Get-Process -Id $PID).SessionId -ne 0) 'A logged-on GUI session is required.'
$screen=[Windows.Forms.Screen]::PrimaryScreen.Bounds
Require ($screen.Width -ge 800 -and $screen.Height -ge 590) 'No usable display for the real SDM window.'
if (!$env:RUNNER_TEMP) { $env:RUNNER_TEMP = [IO.Path]::GetTempPath() }
$root=Join-Path $env:RUNNER_TEMP ('sdm-reference-smoke-' + [guid]::NewGuid().ToString('N'))
$env:SDM_DATA_DIR=Join-Path $root 'data'
$files=Join-Path $root 'files'
$env:SDM_REFERENCE_UI='1'; $env:SDM_OFFSCREEN='1'; $env:SDM_OFFSCREEN_AT='40,30'; $env:SDM_ZOOM='1'
New-Item -ItemType Directory -Force $env:SDM_DATA_DIR,$files | Out-Null
function From-CodePoints([int[]]$a) { -join ($a | ForEach-Object { [char]$_ }) }
$activeCaption = From-CodePoints @(0x642,0x64A,0x62F,0x20,0x627,0x644,0x62A,0x646,0x632,0x64A,0x644)
$allCaption = From-CodePoints @(0x62C,0x645,0x64A,0x639,0x20,0x627,0x644,0x62A,0x646,0x632,0x64A,0x644,0x627,0x62A)
$env:SDM_OPEN_LOG=Join-Path $root 'opens.txt'
$serverScript=Join-Path $root 'loopback.py'
@'
from http.server import ThreadingHTTPServer,BaseHTTPRequestHandler
from pathlib import Path
import re,sys,time
class Handler(BaseHTTPRequestHandler):
    def log_message(self,*args): pass
    def do_HEAD(self): self.answer(False)
    def do_GET(self): self.answer(True)
    def answer(self,body):
        n=64*1024**2; a,b=0,n-1
        r=self.headers.get('Range'); match=re.fullmatch(r'bytes=(\d+)-(\d*)',r or '')
        if match: a=int(match[1]); b=min(b,int(match[2]) if match[2] else b)
        self.send_response(206 if match else 200)
        self.send_header('Content-Type','application/octet-stream'); self.send_header('Accept-Ranges','bytes')
        self.send_header('Content-Length',str(b-a+1))
        if match: self.send_header('Content-Range',f'bytes {a}-{b}/{n}')
        self.end_headers()
        if body:
            try:
                while a<=b:
                    c=min(32768,b-a+1); self.wfile.write(bytes(c)); a+=c; time.sleep(.14)
            except (BrokenPipeError,ConnectionResetError): pass
s=ThreadingHTTPServer(('127.0.0.1',0),Handler)
Path(sys.argv[1]).write_text(str(s.server_port),encoding='ascii')
s.serve_forever()
'@ | Set-Content -Encoding utf8NoBOM $serverScript
$portFile=Join-Path $root 'port.txt'
$server=Start-Process python -ArgumentList ('"{0}" "{1}"' -f $serverScript,$portFile) -WindowStyle Hidden -PassThru
$app=$null; $bmp=$null
function Wait-Value([scriptblock]$Probe,[int]$Seconds) {
 $deadline=(Get-Date).AddSeconds($Seconds)
 do { $answer=& $Probe; if ($answer) {return $answer}; Start-Sleep -Milliseconds 300 } while ((Get-Date) -lt $deadline)
 return $null
}
function Call-Api([string]$Action,[int[]]$Ids=@()) {
 $endpoint=Get-Content (Join-Path $env:SDM_DATA_DIR 'ipc.json') -Raw | ConvertFrom-Json
 $conn=[Net.Sockets.TcpClient]::new('127.0.0.1',[int]$endpoint.port)
 try {
  $conn.ReceiveTimeout=6500; $conn.SendTimeout=6500
  $stream=$conn.GetStream()
  $request=@{token=$endpoint.token}
  if ($Action -eq 'status') {$request.query='list'} else {$request.action=$Action;$request.ids=$Ids}
  $message=$request | ConvertTo-Json -Compress
  $bytes=[Text.Encoding]::UTF8.GetBytes($message+"`n")
  $stream.Write($bytes,0,$bytes.Length)
  $reader=[IO.StreamReader]::new($stream,[Text.Encoding]::UTF8)
  $answer=$reader.ReadLine()
  Require (![string]::IsNullOrWhiteSpace($answer)) 'SDM API did not answer.'
  return ($answer | ConvertFrom-Json)
 } finally { $conn.Dispose() }
}
function RowExists([IntPtr]$Handle,[string]$File) {
 $ua=[System.Windows.Automation.AutomationElement]::FromHandle($Handle)
 $kind=[System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::ListItem)
 foreach ($el in $ua.FindAll([System.Windows.Automation.TreeScope]::Descendants,$kind)) {
  $r=$el.Current.BoundingRectangle
  if (!$r.IsEmpty -and $r.Width -gt 1 -and $r.Height -gt 1 -and $el.Current.Name.Contains($File)) { return $true }
 }
 return $false
}
function Tap([IntPtr]$Handle,[string]$Caption) {
 $ua=[System.Windows.Automation.AutomationElement]::FromHandle($Handle)
 $name=[System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::NameProperty,$Caption)
 foreach ($el in $ua.FindAll([System.Windows.Automation.TreeScope]::Descendants,$name)) {
  if ($el.Current.ControlType -ne [System.Windows.Automation.ControlType]::Button) {continue}
  $r=$el.Current.BoundingRectangle
  if ($r.IsEmpty -or $r.Width -lt 4 -or $r.Height -lt 4) {continue}
  [SmokeWin]::SetCursorPos([int]($r.X+$r.Width/2),[int]($r.Y+$r.Height/2)) | Out-Null
  [SmokeWin]::mouse_event(2,0,0,0,[UIntPtr]::Zero)
  [SmokeWin]::mouse_event(4,0,0,0,[UIntPtr]::Zero)
  return $true
 }
 return $false
}
try {
 $port=Wait-Value {if (Test-Path $portFile) {Get-Content $portFile -Raw}} 10
 Require (!!$port) 'Loopback fixture failed.'
 function Item([int]$id,[string]$name,[string]$state,[int64]$total,[int64]$done) {
  $path=Join-Path $files $name
  if ($state -eq 'Complete') { [IO.File]::WriteAllText($path,'Synthetic test row') }
  @{ id=$id;url="http://127.0.0.1:$port/$name";file_name=$name;dest=$path;size=$total;downloaded=$done;status=$state;category='General';description='';resumable=$true }
 }
 $rows=@((Item 1 'sample-video.mp4' 'Queued' 67108864 0),(Item 2 'guide.pdf' 'Complete' 8388608 8388608),(Item 3 'sample-data.bin' 'Queued' 67108864 0),(Item 4 'archive.zip' 'Stopped' 26214400 6619136))
 $settings=@{language='ar';language_asked=$true;helpers_asked=$true;extension_asked=$true;update_check=$false;drop_target=$false;torrent_dht=$false;torrent_lsd=$false;torrent_upnp=$false;torrent_incoming=$false;show_complete=$false;automation_api=$true;remote_on=$false}
 @{next_id=5;version=2;items=$rows;settings=$settings} | ConvertTo-Json -Depth 6 | Set-Content -Encoding utf8NoBOM (Join-Path $env:SDM_DATA_DIR 'downloads.json')
 $app=Start-Process $exe -PassThru
 $handle=Wait-Value {$app.Refresh(); if ($app.HasExited) {throw 'SDM ended before showing a window.'}; if ($app.MainWindowHandle -ne [IntPtr]::Zero) {$app.MainWindowHandle}} 30
 Require (!!$handle) 'SDM did not show a visible window.'
 [SmokeWin]::MoveWindow($handle,$screen.X+8,$screen.Y+8,[Math]::Min(1268,$screen.Width-16),[Math]::Min(842,$screen.Height-34),$true)|Out-Null
 [SmokeWin]::SetForegroundWindow($handle)|Out-Null
 (New-Object -ComObject WScript.Shell).AppActivate($app.Id)|Out-Null
 Require (!!(Wait-Value {[SmokeWin]::GetForegroundWindow() -eq $handle} 10)) 'The app is not in the foreground.'
 Require (!!(Wait-Value {Test-Path (Join-Path $env:SDM_DATA_DIR 'ipc.json')} 10)) 'The isolated app has no automation endpoint.'
 Require (!!(Wait-Value {RowExists $handle 'guide.pdf'} 10)) 'The completed fixture row was not visible in the actual GUI.'
 $started=Call-Api 'start' @(1,3)
 Require (@($started.done).Count -eq 2) 'The app did not start both synthetic local downloads.'
 $active=Wait-Value { $r=Call-Api 'status'; @($r.downloads | Where-Object {$_.status -eq 'Downloading' -and $_.downloaded -gt 0}).Count -eq 2 } 15
 Require (!!$active) 'Both synthetic transfers were not active with nonzero bytes.'
 Require (Tap $handle $activeCaption) 'The real Arabic active filter could not be clicked.'
 Require (!!(Wait-Value { (RowExists $handle 'sample-video.mp4') -and !(RowExists $handle 'guide.pdf') } 8)) 'The active filter did not hide the completed row while keeping the active row.'
 Require (Tap $handle $allCaption) 'The real Arabic all-downloads filter could not be clicked.'
 Require (!!(Wait-Value { RowExists $handle 'guide.pdf' } 8)) 'Returning to All did not restore the completed row.'
 Require ([SmokeWin]::GetForegroundWindow() -eq $handle) 'SDM lost the foreground before capture.'
 $rc=New-Object SmokeWin+Rect;$pt=New-Object SmokeWin+Point
 Require ([SmokeWin]::GetClientRect($handle,[ref]$rc) -and [SmokeWin]::ClientToScreen($handle,[ref]$pt)) 'Could not determine the SDM client bounds.'
 Require ($rc.Right -ge 720 -and $rc.Bottom -ge 500 -and $pt.X -ge $screen.Left -and $pt.Y -ge $screen.Top -and $pt.X+$rc.Right -le $screen.Right -and $pt.Y+$rc.Bottom -le $screen.Bottom) 'The SDM client was clipped or too small.'
 [SmokeWin]::SetCursorPos(($pt.X+2),($pt.Y+2))|Out-Null
 Start-Sleep -Milliseconds 650
 $bmp=[Drawing.Bitmap]::new($rc.Right,$rc.Bottom)
 $graphic=[Drawing.Graphics]::FromImage($bmp)
 try { $graphic.CopyFromScreen($pt.X,$pt.Y,0,0,$bmp.Size) } finally {$graphic.Dispose()}
 $blue=$bmp.GetPixel(8,56);$light=$bmp.GetPixel([int]($bmp.Width*0.71),[int]($bmp.Height*0.46))
 Require ($blue.B -gt ($blue.R+50) -and $light.R -ge 180 -and $light.G -ge 180 -and $light.B -ge 180) 'Captured image was blank or missing expected SDM visual regions.'
 $mem=[IO.MemoryStream]::new()
 try { $bmp.Save($mem,[Drawing.Imaging.ImageFormat]::Png);$png=$mem.ToArray() } finally {$mem.Dispose()}
 Require ($png.Length -ge 12000 -and $png.Length -le 390000) 'Screenshot encoded outside the expected size bounds.'
 $sha=[Convert]::ToHexString([Security.Cryptography.SHA256]::HashData($png)).ToLowerInvariant()
 Write-Output "SMOKE_VERIFIED active filter and real Windows GUI; $($bmp.Width)x$($bmp.Height)"
 if ($Output) {[IO.File]::WriteAllBytes($Output,$png)}
 if ($PrivateLog) {
  $encoded=[Convert]::ToBase64String($png); $len=1500
  Write-Output "SDM_PNG_META $($png.Length) $sha"
  for ($i=0;$i -lt $encoded.Length;$i+=$len) { Write-Output ('SDM_PNG_CHUNK {0:0000} {1}' -f [int]($i/$len),$encoded.Substring($i,[Math]::Min($len,$encoded.Length-$i))) }
  Write-Output 'SDM_PNG_END'
 }
} finally {
 if ($bmp) {$bmp.Dispose()}
 if ($app -and !$app.HasExited) {
  try { Call-Api 'pause' @(1,3) | Out-Null; Start-Sleep -Milliseconds 550; [void][Diagnostics.Process]::Start($exe,'/exit'); [void]$app.WaitForExit(8000) } catch { }
  if (!$app.HasExited) { Stop-Process -Id $app.Id -Force }
 }
 if (!$server.HasExited) {Stop-Process -Id $server.Id -Force}
}
