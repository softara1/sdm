param([string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing,UIAutomationClient,UIAutomationTypes
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class M3 { [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y); [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint dx,uint dy,uint d,UIntPtr e); }'
New-Item -ItemType Directory -Force $Out | Out-Null
$log=@(); function Log($m){ $script:log += $m; $m }
function Shot($n){ $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out\$n.png"); $g.Dispose(); $im.Dispose() }
function Click($x,$y){ [M3]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; [M3]::mouse_event(2,0,0,0,[UIntPtr]::Zero); [M3]::mouse_event(4,0,0,0,[UIntPtr]::Zero) }
function RClick($x,$y){ [M3]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; [M3]::mouse_event(8,0,0,0,[UIntPtr]::Zero); [M3]::mouse_event(16,0,0,0,[UIntPtr]::Zero) }
$root=[System.Windows.Automation.AutomationElement]::RootElement
# throttled server: HTTP/1.1, attachment disposition, Range support, request log
New-Item -ItemType Directory -Force 'C:\gm\dl' | Out-Null
@'
import http.server, socketserver, time, os
SIZE=30*1024*1024
LOG=open(r'C:\gm\srvlog.txt','a',buffering=1)
class H(http.server.BaseHTTPRequestHandler):
    protocol_version='HTTP/1.1'
    def _send(self, start, end, status):
        n=end-start
        self.send_response(status)
        self.send_header('Content-Type','application/octet-stream')
        self.send_header('Content-Disposition','attachment; filename="'+os.path.basename(self.path).split("?")[0]+'"')
        self.send_header('Accept-Ranges','bytes')
        if status==206: self.send_header('Content-Range','bytes %d-%d/%d'%(start,end-1,SIZE))
        self.send_header('Content-Length',str(n))
        self.end_headers()
        buf=b'x'*16384; sent=0
        try:
            while sent<n:
                self.wfile.write(buf); sent+=len(buf); time.sleep(0.25)
        except Exception: pass
    def do_HEAD(self):
        LOG.write('HEAD %s range=%s\n'%(self.path,self.headers.get('Range')))
        self.send_response(200)
        self.send_header('Content-Type','application/octet-stream')
        self.send_header('Accept-Ranges','bytes')
        self.send_header('Content-Length',str(SIZE))
        self.end_headers()
    def do_GET(self):
        LOG.write('GET %s range=%s\n'%(self.path,self.headers.get('Range')))
        rng=self.headers.get('Range')
        if rng:
            try:
                a=rng.replace('bytes=','').split('-'); start=int(a[0]); end=int(a[1])+1 if len(a)>1 and a[1] else SIZE
                self._send(start,min(end,SIZE),206); return
            except Exception: pass
        self._send(0,SIZE,200)
    def log_message(self,*a): pass
class T(socketserver.ThreadingMixIn, http.server.HTTPServer): daemon_threads=True
T(('127.0.0.1',8140),H).serve_forever()
'@ | Set-Content C:\gm\slow.py
$py = Start-Process python -ArgumentList 'C:\gm\slow.py' -PassThru -WindowStyle Hidden -RedirectStandardError 'C:\gm\srv-err.txt'; Start-Sleep -Seconds 2
# official trial through the Chocolatey package (it downloads IDM's own installer)
choco install internet-download-manager -y --no-progress 2>&1 | Select-Object -Last 8 | ForEach-Object { Log "choco: $_" }
$idm = Get-ChildItem 'C:\Program Files (x86)\Internet Download Manager','C:\Program Files\Internet Download Manager' -Filter IDMan.exe -ErrorAction SilentlyContinue | Select-Object -First 1
Log "idm exe: $($idm.FullName)"
if (-not $idm) { $log | Out-File "$Out\idm-log.txt"; Shot 'idm-00-not-installed'; exit 0 }
function Wins { $o=@(); foreach($e in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ $r=$e.Current.BoundingRectangle; $o += [pscustomobject]@{name=$e.Current.Name;cls=$e.Current.ClassName;pid=$e.Current.ProcessId;x=$r.X;y=$r.Y;w=$r.Width;h=$r.Height;off=$e.Current.IsOffscreen} }; $o }
function Dump($t){ Wins | % { Log ("$t top '"+$_.name+"' class "+$_.cls+" "+[int]$_.x+","+[int]$_.y+" "+[int]$_.w+"x"+[int]$_.h+" off="+$_.off) } }
function ProgWins { Wins | ? { $_.cls -eq '#32770' -and $_.name -match 'idm\d\.bin' -and $_.w -gt 500 -and -not $_.off } }
function DismissDialogs {
  # html-warning dialogs are #32770 titled like the file name but smaller than a progress window
  foreach($w in (Wins | ? { $_.cls -eq '#32770' -and $_.w -lt 500 -and $_.name -match '\.bin$|integration' })){
    $ae=$root.FindFirst('Children',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$w.name)))
    if($ae){ $yes=$ae.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,'Yes')))
      if($yes){ $r=$yes.Current.BoundingRectangle; Log "dismiss: clicking Yes on '$($w.name)'"; Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); Start-Sleep -Seconds 2 }
      else { $cl=$ae.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,'Close')))
        if($cl){ $r=$cl.Current.BoundingRectangle; Log "dismiss: clicking Close on '$($w.name)'"; Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); Start-Sleep -Seconds 2 } } } } }
Start-Process $idm.FullName -ArgumentList '/onlyd' -ErrorAction SilentlyContinue; Start-Sleep -Seconds 8; DismissDialogs; Shot 'idm-01-started'
foreach ($n in 1..3) { Start-Process $idm.FullName -ArgumentList '/d',"http://127.0.0.1:8140/f$n.bin",'/n','/p','C:\gm\dl','/f',"idm$n.bin"; Start-Sleep -Seconds 5; DismissDialogs }
Start-Sleep -Seconds 5; DismissDialogs; Shot 'idm-02-three-downloads'; Dump 'A'
Log "progress windows: $(@(ProgWins).Count)"
# tray icon: search the notification area toolbar only (never the taskbar buttons)
function FindTray {
  foreach($e in $root.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){
    if($e.Current.ControlType.ProgrammaticName -match 'Button'){
      $r=$e.Current.BoundingRectangle
      if($r.Y -gt 600 -and $e.Current.Name -match 'Internet Download Manager' -and $e.Current.Name -notmatch 'running windows'){ Log "tray icon candidate: '$($e.Current.Name)' at $([int]$r.X),$([int]$r.Y)"; return $e }
    }
  }
  $null }
function TrayDump {
  $n=0; foreach($e in $root.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){
    if($e.Current.ControlType.ProgrammaticName -match 'Button'){ $r=$e.Current.BoundingRectangle
      if($r.Y -gt 600 -and $n++ -lt 60){ Log ("traydump '"+$e.Current.Name+"' class "+$e.Current.ClassName+" "+[int]$r.X+","+[int]$r.Y+" "+[int]$r.Width+"x"+[int]$r.Height) } } } }
function TrayDump {
  $n=0; foreach($e in $root.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){
    if($e.Current.ControlType.ProgrammaticName -match 'Button'){ $r=$e.Current.BoundingRectangle
      if($r.Y -gt 600 -and $n++ -lt 60){ Log ("traydump '"+$e.Current.Name+"' class "+$e.Current.ClassName+" "+[int]$r.X+","+[int]$r.Y+" "+[int]$r.Width+"x"+[int]$r.Height) } } } }
function TrayButton {
  $b=FindTray
  if(-not $b){ $ch=$null
    foreach($e in $root.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.ControlType.ProgrammaticName -match 'Button' -and $e.Current.Name -match 'Hidden|Chevron'){ $ch=$e; break } }
    if($ch){ $r=$ch.Current.BoundingRectangle; Log "chevron: '$($ch.Current.Name)'"; Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); Start-Sleep -Seconds 2; $b=FindTray } }
  if(-not $b){ TrayDump }
  $b }
function ListMenu($tag){ foreach($e in $root.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.ControlType.ProgrammaticName -match 'MenuItem'){ Log ("$tag menu entry: '"+$e.Current.Name+"'") } } }
function TrayClick($shotname,$right){
  $b=TrayButton
  if($b){ $r=$b.Current.BoundingRectangle; $x=[int]($r.X+$r.Width/2); $y=[int]($r.Y+$r.Height/2); if($right){ RClick $x $y } else { Click $x $y }; Start-Sleep -Seconds 2; Shot $shotname; ListMenu $shotname; return $true }
  Shot "$shotname-notfound"; Log "tray icon not found for $shotname"; $false }
Shot 'idm-03-windows'
# hide each progress window with its arrow button (leftmost caption button)
foreach($w in @(ProgWins)){ $mx=[int]($w.x+$w.w-168); $my=[int]($w.y+15); Log "hide via arrow at $mx,$my on '$($w.name)'"; Click $mx $my; Start-Sleep -Seconds 2 }
Shot 'idm-04-after-hide'; Dump 'B'
Log "progress windows after hide: $(@(ProgWins).Count)"
$okR=TrayClick 'idm-05-tray-right-click' $true
Start-Sleep -Seconds 1
# dismiss whatever menu is open, then left click
$wshell=New-Object -ComObject WScript.Shell; $wshell.SendKeys('{ESC}'); Start-Sleep -Seconds 1
$okL=TrayClick 'idm-06-tray-left-click' $false
# click a menu entry that names a download, if any, to show restore behaviour
$entry=$null; foreach($e in $root.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.ControlType.ProgrammaticName -match 'MenuItem' -and $e.Current.Name -match 'idm\d\.bin|%'){ $entry=$e; break } }
if($entry){ $r=$entry.Current.BoundingRectangle; Log "clicking download entry '$($entry.Current.Name)'"; Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); Start-Sleep -Seconds 3; Shot 'idm-07-restored-one'; Dump 'C' }
else { $wshell.SendKeys('{ESC}'); Log 'no download entry found in the tray menu' }
Log "progress windows at end: $(@(ProgWins).Count)"
$log | Out-File "$Out\idm-log.txt"
Copy-Item 'C:\gm\srvlog.txt' "$Out\srvlog.txt" -ErrorAction SilentlyContinue
Copy-Item 'C:\gm\srv-err.txt' "$Out\srv-err.txt" -ErrorAction SilentlyContinue
Stop-Process -Id $py.Id -Force -ErrorAction SilentlyContinue
