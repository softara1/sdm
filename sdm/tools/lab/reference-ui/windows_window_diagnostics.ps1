param([Parameter(Mandatory)][string]$Exe,
      [Parameter(Mandatory)][string]$Output,
      [string]$Version = '1.0.2',
      [switch]$RequirePackagedDefault,
      [switch]$PrivateDiagnosticLog,
      [switch]$ShellControls)
# Dedicated interactive desktop and synthetic fixture only. Log image only by explicit switch.
$ErrorActionPreference = 'Stop'
$exe = (Resolve-Path $Exe).Path
$Output = [IO.Path]::GetFullPath($Output)
if ([IO.Path]::GetExtension($Output) -ne '.png' -or (Test-Path -LiteralPath $Output)) { throw 'Choose a new local PNG path.' }
if (!(Test-Path -LiteralPath ([IO.Path]::GetDirectoryName($Output)) -PathType Container)) { throw 'The PNG parent directory must already exist.' }
[Console]::OutputEncoding = [Text.Encoding]::UTF8
Add-Type -AssemblyName System.Windows.Forms,System.Drawing,UIAutomationClient,UIAutomationTypes
Add-Type @'
using System;
using System.Runtime.InteropServices;
using System.Collections.Generic;
using System.Text;
public static class SmokeWin {
 [StructLayout(LayoutKind.Sequential)] public struct Point { public int X,Y; }
 [StructLayout(LayoutKind.Sequential)] public struct Rect { public int Left,Top,Right,Bottom; }
 [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
 [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr w, out Rect rc);
 [DllImport("user32.dll")] public static extern bool ClientToScreen(IntPtr w,ref Point p);
 [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr w,int x,int y,int width,int height,bool draw);
 [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr w);
 [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
 [DllImport("user32.dll")] public static extern bool ShowWindowAsync(IntPtr w,int cmd);
 [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr w);
 [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr w,out uint pid);
 public delegate bool WindowVisitor(IntPtr w, IntPtr arg);
 [DllImport("user32.dll")] public static extern bool EnumWindows(WindowVisitor visitor,IntPtr arg);
 [DllImport("user32.dll")] public static extern IntPtr GetWindow(IntPtr w,uint command);
 [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr w,out Rect rc);
 [DllImport("user32.dll")] public static extern IntPtr WindowFromPoint(Point p);
 [DllImport("user32.dll")] public static extern IntPtr GetAncestor(IntPtr w,uint flag);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] public static extern int GetWindowText(IntPtr w,StringBuilder buf,int max);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] public static extern int GetClassName(IntPtr w,StringBuilder buf,int max);
 [DllImport("dwmapi.dll")] public static extern int DwmGetWindowAttribute(IntPtr h,int attribute,out Rect rc,int size);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] public static extern IntPtr FindWindow(string cls,string title);
 [DllImport("user32.dll")] public static extern bool IsIconic(IntPtr w);
 [StructLayout(LayoutKind.Sequential)] public struct NotifyId { public uint Size; public IntPtr Wnd; public uint Icon; public Guid Guid; }
 [DllImport("shell32.dll")] public static extern int Shell_NotifyIconGetRect(ref NotifyId id,out Rect rect);
 public static int TrayRect(out Rect rect) {
  var id=new NotifyId { Size=(uint)Marshal.SizeOf<NotifyId>(),Guid=new Guid("3c9f1a7b-5d2e-48b4-9f61-7a2c3d4e5f60") };
  return Shell_NotifyIconGetRect(ref id,out rect);
 }
 public class Candidate {
  public IntPtr Handle; public IntPtr Owner; public string Title; public string Class; public Rect Bounds; public bool Foreground;
  public override string ToString() { return String.Format("HWND={0} title={1} class={2} owner={3} area={4},{5}..{6},{7} foreground={8}",Handle,Title,Class,Owner,Bounds.Left,Bounds.Top,Bounds.Right,Bounds.Bottom,Foreground); }
 }
 public static Candidate[] Visible(int pid) {
  var result = new List<Candidate>(); var front = GetForegroundWindow();
  EnumWindows((w,arg)=>{ uint owner; GetWindowThreadProcessId(w,out owner); if (owner != (uint)pid || !IsWindowVisible(w)) return true;
    var t=new StringBuilder(256); var c=new StringBuilder(256); Rect box;
    if (!GetWindowRect(w,out box)) return true;
    GetWindowText(w,t,t.Capacity); GetClassName(w,c,c.Capacity);
    result.Add(new Candidate{Handle=w,Owner=GetWindow(w,4),Title=t.ToString(),Class=c.ToString(),Bounds=box,Foreground=w==front}); return true; },IntPtr.Zero);
  return result.ToArray();
 }
 public static bool FullBounds(IntPtr h,out Rect rc) {
  if (DwmGetWindowAttribute(h,9,out rc,Marshal.SizeOf<Rect>())==0 && rc.Right>rc.Left && rc.Bottom>rc.Top) return true;
  return GetWindowRect(h,out rc);
 }
 public static bool PointBelongsTo(IntPtr h,int x,int y) { var p=new Point{X=x,Y=y}; return GetAncestor(WindowFromPoint(p),2)==h; }
 [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y);
 [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint x,uint y,uint d,UIntPtr e);
}
'@
function Require([bool]$Value,[string]$Name) { if (!$Value) { throw $Name } }
[SmokeWin]::SetProcessDPIAware() | Out-Null
Require ([Environment]::UserInteractive -and (Get-Process -Id $PID).SessionId -ne 0) 'A logged-on GUI session is required.'
$screen=[Windows.Forms.Screen]::PrimaryScreen.WorkingArea
Remove-Item Env:SDM_TEST_TRAY_VISIBLE -ErrorAction SilentlyContinue
Require ($screen.Width -ge 800 -and $screen.Height -ge 590) 'No usable display for the real SDM window.'
if (!$env:RUNNER_TEMP) { $env:RUNNER_TEMP = [IO.Path]::GetTempPath() }
$root=Join-Path $env:RUNNER_TEMP ('sdm-reference-smoke-' + [guid]::NewGuid().ToString('N'))
$env:SDM_DATA_DIR=Join-Path $root 'data'
$files=Join-Path $root 'files'
if ($RequirePackagedDefault) {
    Remove-Item Env:SDM_REFERENCE_UI,Env:SDM_BUILD_PRIVATE_REFERENCE_UI -ErrorAction SilentlyContinue
} else { $env:SDM_REFERENCE_UI='1' }
$env:SDM_ZOOM='1'
Remove-Item Env:SDM_OFFSCREEN,Env:SDM_OFFSCREEN_AT -ErrorAction SilentlyContinue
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
$app=$null
function Wait-Value([scriptblock]$Probe,[int]$Seconds) {
 $deadline=(Get-Date).AddSeconds($Seconds)
 do { $answer=& $Probe; if ($answer) {return $answer}; Start-Sleep -Milliseconds 300 } while ((Get-Date) -lt $deadline)
 return $null
}
function Log-WindowCandidates([int]$PidNumber) {
 $c=[SmokeWin]::Visible($PidNumber)
 Write-Host ("Process {0}; {1} visible windows; raw foreground HWND={2}" -f $PidNumber,$c.Length,[SmokeWin]::GetForegroundWindow())
 foreach ($w in $c | Select-Object -First 16) { Write-Host ($w.ToString()) }
}
function Find-MainWindow([Diagnostics.Process]$Process,[string]$ExpectedTitle) {
 $Process.Refresh()
 if ($Process.HasExited) { throw 'SDM ended before showing its main window.' }
 $c=@([SmokeWin]::Visible($Process.Id) | Where-Object {
  $_.Title -ceq $ExpectedTitle -and $_.Owner -eq [IntPtr]::Zero -and
  ($_.Bounds.Right-$_.Bounds.Left) -ge 600 -and ($_.Bounds.Bottom-$_.Bounds.Top) -ge 350
 })
 if ($c.Count -eq 1) { return $c[0].Handle }
}
function Activate-App([IntPtr]$Handle) {
 [SmokeWin]::ShowWindowAsync($Handle,9)|Out-Null
 [SmokeWin]::SetForegroundWindow($Handle)|Out-Null
 Start-Sleep -Milliseconds 300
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
function Log-Tree([IntPtr]$Handle) {
 try {
  $ua=[System.Windows.Automation.AutomationElement]::FromHandle($Handle)
  $tree=$ua.FindAll([System.Windows.Automation.TreeScope]::Descendants,[System.Windows.Automation.Condition]::TrueCondition)
  Write-Host ("UIA selected root type={0}; name={1}; raw descendant count={2}" -f $ua.Current.ControlType.ProgrammaticName,$ua.Current.Name,$tree.Count)
  foreach ($el in $tree | Select-Object -First 65) {
   $c=$el.Current
   Write-Host ("UIA type={0}; name={1}; offscreen={2}; bounds={3}" -f $c.ControlType.ProgrammaticName,$c.Name,$c.IsOffscreen,$c.BoundingRectangle)
  }
 } catch { Write-Host ('UIA diagnostic unavailable: '+$_.Exception.GetType().Name) }
}
function Save-Frame([IntPtr]$Handle) {
 Require ([SmokeWin]::GetForegroundWindow() -eq $Handle) 'Will not capture a nonforeground main window.'
 $rect=New-Object SmokeWin+Rect
 Require ([SmokeWin]::FullBounds($Handle,[ref]$rect)) 'No full outer-frame bounds.'
 $w=$rect.Right-$rect.Left; $h=$rect.Bottom-$rect.Top
 Require ($w -ge 720 -and $h -ge 500 -and $rect.Left -ge $screen.Left -and $rect.Top -ge $screen.Top -and $rect.Right -le $screen.Right -and $rect.Bottom -le $screen.Bottom) 'The full window was clipped or too small.'
 foreach ($probe in @(@(0.20,0.10),@(0.50,0.50),@(0.83,0.77))) {
  Require ([SmokeWin]::PointBelongsTo($Handle,[int]($rect.Left+$w*$probe[0]),[int]($rect.Top+$h*$probe[1]))) 'A different window covers a capture probe.'
 }
 $frame=[Drawing.Bitmap]::new($w,$h)
 try {
  $graphic=[Drawing.Graphics]::FromImage($frame)
  try { $graphic.CopyFromScreen($rect.Left,$rect.Top,0,0,$frame.Size) } finally { $graphic.Dispose() }
  $hero=$frame.GetPixel([int]($w*0.17),[int]($h*0.11))
  Require ($hero.B -gt ($hero.R+40)) 'The sample does not show the expected blue hero.'
  $frame.Save($Output,[Drawing.Imaging.ImageFormat]::Png)
 } finally { $frame.Dispose() }
 $sha=(Get-FileHash -LiteralPath $Output -Algorithm SHA256).Hash.ToLowerInvariant()
 Write-Host ("Saved full-window diagnostic {0}x{1}; SHA256={2}" -f $w,$h,$sha)
 if ($PrivateDiagnosticLog) {
  $png=[IO.File]::ReadAllBytes($Output)
  Require ($png.Length -ge 12000 -and $png.Length -le 550000) 'PNG size outside authorized diagnostic bounds.'
  $encoded=[Convert]::ToBase64String($png); $len=1500
  Write-Host "SDM_PNG_META $($png.Length) $sha"
  for ($i=0;$i -lt $encoded.Length;$i+=$len) { Write-Host ('SDM_PNG_CHUNK {0:0000} {1}' -f [int]($i/$len),$encoded.Substring($i,[Math]::Min($len,$encoded.Length-$i))) }
  Write-Host 'SDM_PNG_END'
 }
}
function RowExists([IntPtr]$Handle,[string]$File) {
 $ua=[System.Windows.Automation.AutomationElement]::FromHandle($Handle)
 $kind=[System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::ListItem)
 foreach ($el in $ua.FindAll([System.Windows.Automation.TreeScope]::Descendants,$kind)) {
  $r=$el.Current.BoundingRectangle
  if (!$el.Current.IsOffscreen -and !$r.IsEmpty -and $r.Width -gt 1 -and $r.Height -gt 1 -and ([string]$el.Current.Name).Contains($File)) { return $true }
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
  $x=[int]($r.X+$r.Width/2);$y=[int]($r.Y+$r.Height/2)
  if ([SmokeWin]::GetForegroundWindow() -ne $Handle -or ![SmokeWin]::PointBelongsTo($Handle,$x,$y)) {continue}
  [SmokeWin]::SetCursorPos($x,$y) | Out-Null
  [SmokeWin]::mouse_event(2,0,0,0,[UIntPtr]::Zero)
  [SmokeWin]::mouse_event(4,0,0,0,[UIntPtr]::Zero)
  return $true
 }
 return $false
}
function Hit-Physical([int]$X,[int]$Y,[int]$Count=1) {
 Require ([SmokeWin]::SetCursorPos($X,$Y)) 'Could not position the mouse.'
 for ($k=0;$k -lt $Count;$k++) {
  [SmokeWin]::mouse_event(2,0,0,0,[UIntPtr]::Zero)
  [SmokeWin]::mouse_event(4,0,0,0,[UIntPtr]::Zero)
  if ($k+1 -lt $Count) { Start-Sleep -Milliseconds 90 }
 }
}
function Shell-Button([IntPtr]$Root,[string]$Pattern) {
 $ua=[System.Windows.Automation.AutomationElement]::FromHandle($Root)
 $type=[System.Windows.Automation.AutomationElement]::ControlTypeProperty
 $kind=[System.Windows.Automation.PropertyCondition]::new($type,[System.Windows.Automation.ControlType]::Button)
 foreach ($e in $ua.FindAll([System.Windows.Automation.TreeScope]::Descendants,$kind)) {
  try {
   $c=$e.Current; $r=$c.BoundingRectangle
   if ($c.Name -match $Pattern -and !$c.IsOffscreen -and !$r.IsEmpty -and $r.Width -ge 8 -and $r.Height -ge 8) {
    $x=[int]($r.X+$r.Width/2); $y=[int]($r.Y+$r.Height/2)
    if ([SmokeWin]::PointBelongsTo($Root,$x,$y)) { [pscustomobject]@{X=$x;Y=$y} }
   }
  } catch [System.Windows.Automation.ElementNotAvailableException] { }
 }
}
function Download-Bytes {
 $a=Call-Api 'status'
 $item=@($a.downloads | Where-Object {$_.id -eq 1 -and $_.status -eq 'Downloading'})
 if ($item.Count -eq 1) { return [int64]$item[0].downloaded }
 return [int64]-1
}
function Run-ShellControls([IntPtr]$Handle,[Diagnostics.Process]$App,[string]$Title) {
 $taskbar=[SmokeWin]::FindWindow('Shell_TrayWnd',$null)
 Require ($taskbar -ne [IntPtr]::Zero) 'Shell-control diagnostic blocked: Explorer taskbar HWND not found.'
 $match='^'+[regex]::Escape($Title)+'(?:$|\s*[-,\(].*)'
 Require (!!(Wait-Value { if (@(Shell-Button $taskbar $match).Count -eq 1) {$true} } 8)) 'The SDM Explorer taskbar button could not be identified uniquely.'
 $minus=From-CodePoints @(0x62A,0x635,0x63A,0x64A,0x631)
 $restoreOk=$false
 try {
  Require (Tap $Handle $minus) 'Could not physically click the drawn Arabic minimize button.'
  Require (!!(Wait-Value { [SmokeWin]::IsIconic($Handle) } 6)) 'Minus did not make the main HWND iconic.'
  $button=@(Shell-Button $taskbar $match)
  Require ($button.Count -eq 1) 'SDM taskbar button not uniquely visible after minimizing.'
  Write-Host 'SHELL_MINIMIZE_STATE_PASS: iconic and real taskbar button still present.'
  Hit-Physical $button[0].X $button[0].Y
  $seenNonIconic=$false; $seenVisible=$false; $seenForeground=$false
  $deadline=(Get-Date).AddSeconds(8)
  do {
   $iconic=[SmokeWin]::IsIconic($Handle)
   $visible=[SmokeWin]::IsWindowVisible($Handle)
   $front=[SmokeWin]::GetForegroundWindow()
   $seenNonIconic=$seenNonIconic -or !$iconic
   $seenVisible=$seenVisible -or $visible
   $seenForeground=$seenForeground -or ($front -eq $Handle)
   $restoreOk=$visible -and !$iconic -and $front -eq $Handle
   if (!$restoreOk) { Start-Sleep -Milliseconds 200 }
  } while (!$restoreOk -and (Get-Date) -lt $deadline)
  Write-Host ("SHELL_TASKBAR_RESTORE: success={0}; sawNonIconic={1}; sawVisible={2}; sawExactForeground={3}; lastIconic={4}; lastVisible={5}; lastForegroundHWND={6}" -f $restoreOk,$seenNonIconic,$seenVisible,$seenForeground,$iconic,$visible,$front)
 } catch { Write-Host ('SHELL_TASKBAR_UNVERIFIED: '+$_.Exception.Message) }
 if (!$restoreOk) {
  # Recovery is only to reach the independent X case, never a taskbar-restore pass.
  $App.Refresh()
  Require (!$App.HasExited) 'Cannot start independent X case: the candidate exited.'
  Activate-App $Handle
  Require (!!(Wait-Value { [SmokeWin]::IsWindowVisible($Handle) -and ![SmokeWin]::IsIconic($Handle) -and [SmokeWin]::GetForegroundWindow() -eq $Handle } 7)) 'Cannot start independent X case: recovery did not produce the original usable window.'
  Write-Host 'SHELL_TASKBAR_RECOVERY: restored programmatically for independent X check only.'
 }
 Require ((Download-Bytes) -gt 0) 'Cannot start independent X case: no active transfer.'
 $close=From-CodePoints @(0x625,0x63A,0x644,0x627,0x642)
 Require (Tap $Handle $close) 'Could not physically click the drawn Arabic close button.'
 Require (!!(Wait-Value { ![SmokeWin]::IsWindowVisible($Handle) -and ![SmokeWin]::IsIconic($Handle) } 7)) 'X did not hide the main window; minimizing is not a tray-only pass.'
 $App.Refresh()
 Require (!$App.HasExited) 'Default X exited the process.'
 Require (!!(Wait-Value { @(Shell-Button $taskbar $match).Count -eq 0 } 7)) 'The SDM Explorer taskbar button remained after X.'
 Require (@([SmokeWin]::Visible($App.Id) | Where-Object { $_.Owner -eq [IntPtr]::Zero -and $_.Title -ne '' }).Count -eq 0) 'An auxiliary app window remains visible after X; not a strict tray-only state.'
 $before=Download-Bytes
 Require ($before -gt 0) 'The isolated HTTP transfer was not running after X.'
 Require (!!(Wait-Value { (Download-Bytes) -gt $before } 12)) 'Download bytes did not advance while the window was hidden.'
 $after=Download-Bytes
 Write-Host ("SHELL_BYTES_WHILE_HIDDEN: {0} -> {1}" -f $before,$after)
 $tray=New-Object SmokeWin+Rect
 $result=[SmokeWin]::TrayRect([ref]$tray)
 if ($result -eq 1) {
  $overflow=@(Shell-Button $taskbar '^(Show hidden icons|Notification area overflow)$')
  Require ($overflow.Count -eq 1) 'Tray icon is registered in overflow, but the actual Explorer overflow button was not uniquely found.'
  Hit-Physical $overflow[0].X $overflow[0].Y
  Start-Sleep -Milliseconds 500
  $result=[SmokeWin]::TrayRect([ref]$tray)
 }
 Require ($result -eq 0 -and $tray.Right -gt $tray.Left -and $tray.Bottom -gt $tray.Top) 'SDM tray icon is not physically locatable; no tray-reopen pass.'
 $x=[int](($tray.Right+$tray.Left)/2); $y=[int](($tray.Bottom+$tray.Top)/2)
 Require ([Windows.Forms.Screen]::PrimaryScreen.Bounds.Contains($x,$y)) 'The tray icon rectangle is outside the test screen.'
 $point=$false
 foreach ($cls in @('Shell_TrayWnd','NotifyIconOverflowWindow','TopLevelWindowForOverflowXamlIsland')) {
  $rootHandle=[SmokeWin]::FindWindow($cls,$null)
  if ($rootHandle -ne [IntPtr]::Zero -and [SmokeWin]::PointBelongsTo($rootHandle,$x,$y)) { $point=$true; break }
 }
 Require $point 'The registered icon rectangle is not on a verified Explorer surface.'
 Hit-Physical $x $y 2
 Require (!!(Wait-Value { [SmokeWin]::IsWindowVisible($Handle) -and [SmokeWin]::GetForegroundWindow() -eq $Handle } 8)) 'Actual SDM tray double-click did not reopen the same main window.'
 Write-Host 'SHELL_CLOSE_PASS: no SDM taskbar button; transfer advanced; physical click of the GUID-located SDM tray icon restored the same window.'
 # Explicit exit is checked independently by SDM's supported /exit command, not attributed to the tray menu.
 [void][Diagnostics.Process]::Start($exe,'/exit')
 Require ($App.WaitForExit(12000) -and $App.ExitCode -eq 0) 'The explicit /exit command did not exit cleanly.'
 Write-Host 'SHELL_EXPLICIT_EXIT_PASS: supported /exit command terminated the same process; tray Exit menu not tested.'
 Require $restoreOk 'Taskbar restore not verified; see independent X/tray and Exit evidence above.'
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
 $settings=@{language='ar';language_asked=$true;helpers_asked=$true;extension_asked=$true;update_check=$false;drop_target=$false;torrent_dht=$false;torrent_lsd=$false;torrent_upnp=$false;torrent_incoming=$false;show_complete=$false;clipboard_autostart=$false;automation_api=$true;remote_on=$false}
 @{next_id=5;version=2;items=$rows;settings=$settings} | ConvertTo-Json -Depth 6 | Set-Content -Encoding utf8NoBOM (Join-Path $env:SDM_DATA_DIR 'downloads.json')
 $app=Start-Process $exe -PassThru -WindowStyle Normal
 $mainTitle=(From-CodePoints @(0x645,0x646,0x632,0x651,0x644,0x20,0x633,0x648,0x62F,0x627,0x646)) + " $Version"
 $handle=Wait-Value { Find-MainWindow $app $mainTitle } 25
 Log-WindowCandidates $app.Id
 Require (!!$handle) 'No unique, unowned main window matched the exact seeded Arabic title.'
 [SmokeWin]::MoveWindow($handle,$screen.X+8,$screen.Y+8,[Math]::Min(1280,$screen.Width-16),[Math]::Min(852,$screen.Height-28),$true)|Out-Null
 Activate-App $handle
 Require (!!(Wait-Value {[SmokeWin]::GetForegroundWindow() -eq $handle} 6)) 'The selected main HWND was not foreground.'
 Require (!!(Wait-Value {Test-Path (Join-Path $env:SDM_DATA_DIR 'ipc.json')} 10)) 'The isolated app has no automation endpoint.'
 $seed=Call-Api 'status'
 $expected=@{1='sample-video.mp4:Queued';2='guide.pdf:Complete';3='sample-data.bin:Queued';4='archive.zip:Stopped'}
 Require (@($seed.downloads).Count -eq 4) 'IPC did not report the four seeded rows.'
 foreach ($item in $seed.downloads) {
  Write-Host ("IPC fixture id={0}; name={1}; status={2}" -f $item.id,$item.file,$item.status)
  Require ($expected[[int]$item.id] -ceq ("{0}:{1}" -f $item.file,$item.status)) 'An IPC fixture row did not match.'
  $expected.Remove([int]$item.id)
 }
 Require ($expected.Count -eq 0) 'A seeded IPC row was missing.'
 # Capture before asserting UIA rows, so absent accessibility nodes cannot suppress diagnostic pixels.
 Save-Frame $handle
 Log-Tree $handle
 Require (!!(Wait-Value {RowExists $handle 'guide.pdf'} 10)) 'The completed fixture was in IPC, but no onscreen UIA ListItem matched on the identified window. Inspect the saved full-window pixels independently.'
 $started=Call-Api 'start' @(1,3)
 Require (@($started.done).Count -eq 2) 'The app did not start both synthetic local downloads.'
 $active=Wait-Value { $r=Call-Api 'status'; @($r.downloads | Where-Object {$_.status -eq 'Downloading' -and $_.downloaded -gt 0}).Count -eq 2 } 15
 Require (!!$active) 'Both synthetic transfers were not active with nonzero bytes.'
 Require (Tap $handle $activeCaption) 'The real Arabic active filter could not be clicked.'
 Require (!!(Wait-Value { (RowExists $handle 'sample-video.mp4') -and !(RowExists $handle 'guide.pdf') } 8)) 'The active filter did not hide the completed row while keeping the active row.'
 Require (Tap $handle $allCaption) 'The real Arabic all-downloads filter could not be clicked.'
 Require (!!(Wait-Value { RowExists $handle 'guide.pdf' } 8)) 'Returning to All did not restore the completed row.'
 Require ([SmokeWin]::GetForegroundWindow() -eq $handle) 'The selected main HWND lost foreground.'
 if ($ShellControls) { Run-ShellControls $handle $app $mainTitle }
 Write-Output 'SMOKE_VERIFIED: fixture import, two loopback starts, and Active/All GUI filter. Full-window diagnostic depicts the seeded pre-transfer state, not the filter or title-bar behavior.'
} finally {
 if ($app -and !$app.HasExited) {
  try { Call-Api 'pause' @(1,3) | Out-Null; Start-Sleep -Milliseconds 550; [void][Diagnostics.Process]::Start($exe,'/exit'); [void]$app.WaitForExit(8000) } catch { }
  if (!$app.HasExited) { Stop-Process -Id $app.Id -Force }
 }
 if (!$server.HasExited) {Stop-Process -Id $server.Id -Force}
}
