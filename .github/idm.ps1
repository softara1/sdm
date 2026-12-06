param([string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing,UIAutomationClient,UIAutomationTypes
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class M3 { [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y); [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint dx,uint dy,uint d,UIntPtr e); }'
New-Item -ItemType Directory -Force $Out | Out-Null
$log=@(); function Log($m){ $script:log += $m; $m }
function Shot($n){ $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out\$n.png"); $g.Dispose(); $im.Dispose() }
function Click($x,$y){ [M3]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; [M3]::mouse_event(2,0,0,0,[UIntPtr]::Zero); [M3]::mouse_event(4,0,0,0,[UIntPtr]::Zero) }
function RClick($x,$y){ [M3]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; [M3]::mouse_event(8,0,0,0,[UIntPtr]::Zero); [M3]::mouse_event(16,0,0,0,[UIntPtr]::Zero) }
$root=[System.Windows.Automation.AutomationElement]::RootElement
# big slow file server
$srv='C:\gm\srv'; New-Item -ItemType Directory -Force $srv | Out-Null
$rng = New-Object System.Random 3; $b = New-Object byte[] 1MB; $fs=[IO.File]::OpenWrite("$srv\big.bin"); 1..60 | % { $rng.NextBytes($b); $fs.Write($b,0,$b.Length) }; $fs.Close()
$py = Start-Process python -ArgumentList "$PSScriptRoot\httpsrv.py",$srv -PassThru -WindowStyle Hidden; Start-Sleep -Seconds 3
# official trial through the Chocolatey package (it downloads IDM's own installer)
choco install internet-download-manager -y --no-progress 2>&1 | Select-Object -Last 25 | ForEach-Object { Log "choco: $_" }
$idm = Get-ChildItem 'C:\Program Files (x86)\Internet Download Manager','C:\Program Files\Internet Download Manager' -Filter IDMan.exe -ErrorAction SilentlyContinue | Select-Object -First 1
Log "idm exe: $($idm.FullName)"
if (-not $idm) { $log | Out-File "$Out\idm-log.txt"; Shot 'idm-00-not-installed'; exit 0 }
Start-Process $idm.FullName -ArgumentList '/onlyd' -ErrorAction SilentlyContinue; Start-Sleep -Seconds 8; Shot 'idm-01-started'
foreach ($n in 1..3) { Start-Process $idm.FullName -ArgumentList '/d',"http://127.0.0.1:8130/slow/big.bin?t=$n",'/n','/p','C:\gm\dl','/f',"idm$n.bin"; Start-Sleep -Seconds 4 }
Start-Sleep -Seconds 4; Shot 'idm-02-three-downloads'
foreach ($e in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ $r=$e.Current.BoundingRectangle; Log ("top '"+$e.Current.Name+"' class "+$e.Current.ClassName+" "+[int]$r.X+","+[int]$r.Y+" "+[int]$r.Width+"x"+[int]$r.Height) }
# its caption buttons
foreach ($e in $root.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.ControlType.ProgrammaticName -match 'Button' -and $e.Current.ProcessId -ne 0){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 0 -and $r.Y -lt 400){ Log ("button '"+$e.Current.Name+"' "+[int]$r.X+","+[int]$r.Y+" "+[int]$r.Width+"x"+[int]$r.Height) } } }
$log | Out-File "$Out\idm-log.txt"
Stop-Process -Id $py.Id -Force -ErrorAction SilentlyContinue
