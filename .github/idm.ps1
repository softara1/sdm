param([string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing,UIAutomationClient,UIAutomationTypes
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class M3 { [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y); [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint dx,uint dy,uint d,UIntPtr e); }'
New-Item -ItemType Directory -Force $Out | Out-Null
$log=@(); function Log($m){ $script:log += $m; $m }
function Shot($n){ $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out\$n.png"); $g.Dispose(); $im.Dispose() }
function Click($x,$y){ [M3]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; [M3]::mouse_event(2,0,0,0,[UIntPtr]::Zero); [M3]::mouse_event(4,0,0,0,[UIntPtr]::Zero) }
function RClick($x,$y){ [M3]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; [M3]::mouse_event(8,0,0,0,[UIntPtr]::Zero); [M3]::mouse_event(16,0,0,0,[UIntPtr]::Zero) }
$root=[System.Windows.Automation.AutomationElement]::RootElement
# throttled single-connection server (no ranges): about 150 KB/s, 30 MB
$srv='C:\gm\srv'; New-Item -ItemType Directory -Force $srv,'C:\gm\dl' | Out-Null
@'
import http.server, socketserver, time
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        n=30*1024*1024
        self.send_response(200); self.send_header('Content-Type','application/octet-stream'); self.send_header('Content-Length',str(n)); self.end_headers()
        buf=b'x'*16384; sent=0
        try:
            while sent<n:
                self.wfile.write(buf); sent+=len(buf); time.sleep(0.1)
        except Exception: pass
    def log_message(self,*a): pass
class T(socketserver.ThreadingMixIn, http.server.HTTPServer): daemon_threads=True
T(('127.0.0.1',8140),H).serve_forever()
'@ | Set-Content C:\gm\slow.py
$py = Start-Process python -ArgumentList 'C:\gm\slow.py' -PassThru -WindowStyle Hidden; Start-Sleep -Seconds 2
# official trial through the Chocolatey package (it downloads IDM's own installer)
choco install internet-download-manager -y --no-progress 2>&1 | Select-Object -Last 25 | ForEach-Object { Log "choco: $_" }
$idm = Get-ChildItem 'C:\Program Files (x86)\Internet Download Manager','C:\Program Files\Internet Download Manager' -Filter IDMan.exe -ErrorAction SilentlyContinue | Select-Object -First 1
Log "idm exe: $($idm.FullName)"
if (-not $idm) { $log | Out-File "$Out\idm-log.txt"; Shot 'idm-00-not-installed'; exit 0 }
Start-Process $idm.FullName -ArgumentList '/onlyd' -ErrorAction SilentlyContinue; Start-Sleep -Seconds 8; Shot 'idm-01-started'
foreach ($n in 1..3) { Start-Process $idm.FullName -ArgumentList '/d',"http://127.0.0.1:8140/f$n.bin",'/n','/p','C:\gm\dl','/f',"idm$n.bin"; Start-Sleep -Seconds 4 }
Start-Sleep -Seconds 4; Shot 'idm-02-three-downloads'
function Dump($t){ foreach ($e in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ $r=$e.Current.BoundingRectangle; Log ("$t top '"+$e.Current.Name+"' class "+$e.Current.ClassName+" "+[int]$r.X+","+[int]$r.Y+" "+[int]$r.Width+"x"+[int]$r.Height+" off="+$e.Current.IsOffscreen) } }
function Btns($t){ foreach ($e in $root.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.ControlType.ProgrammaticName -match 'Button|TitleBar'){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 0 -and $r.Y -lt 700 -and $e.Current.ClassName -ne 'TrayNotifyWnd'){ Log ("$t ctl "+$e.Current.ControlType.ProgrammaticName+" '"+$e.Current.Name+"' "+[int]$r.X+","+[int]$r.Y+" "+[int]$r.Width+"x"+[int]$r.Height) } } } }
Dump 'A'; Btns 'A'
function FindTray { foreach($cls in 'Shell_TrayWnd','NotifyIconOverflowWindow'){ $c=$root.FindFirst('Children',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ClassNameProperty,$cls))); if($c){ foreach($e in $c.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.Name -match 'Internet Download Manager|IDM' -and $e.Current.ControlType.ProgrammaticName -match 'Button'){ Log "tray candidate in $cls : '$($e.Current.Name)'"; return $e } } } }; $null }
function TrayOpen($shotname,$right){
  $b = FindTray
  if (-not $b) { $ch=$root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,'Show Hidden Icons'))); if($ch){ $r=$ch.Current.BoundingRectangle; Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); Start-Sleep -Seconds 2; $b = FindTray } }
  if ($b) { $r=$b.Current.BoundingRectangle; $x=[int]($r.X+$r.Width/2); $y=[int]($r.Y+$r.Height/2); if($right){ RClick $x $y } else { Click $x $y }; Start-Sleep -Seconds 2; Shot $shotname
    foreach ($e in $root.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.ControlType.ProgrammaticName -match 'MenuItem'){ Log ("$shotname menu entry: '"+$e.Current.Name+"'") } } ; return $true }
  Shot "$shotname-notfound"; Log "tray icon not found for $shotname"; $false }
Shot 'idm-03-windows'
# hide each progress window with its arrow button: find by title that carries a percent or file name
$prog = @(); foreach ($e in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.ClassName -eq '#32770' -and $e.Current.Name -match '%|idm|f[123]\.bin|Download'){ $prog += $e } }
Log "progress-like windows: $($prog.Count)"
$null = TrayOpen 'idm-04-tray-left-click' $false
$null = TrayOpen 'idm-05-tray-right-click' $true
$log | Out-File "$Out\idm-log.txt"
Stop-Process -Id $py.Id -Force -ErrorAction SilentlyContinue
