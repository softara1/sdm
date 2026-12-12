param([string]$Setup,[string]$Out='capture')
. "$PSScriptRoot\cap.ps1"
New-Item -ItemType Directory -Force $Out | Out-Null
$full=(Resolve-Path $Out).Path
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
$ws = New-Object -ComObject WScript.Shell
function L($m){ $m | Tee-Object -Append "$full\take.log" }
L "build sha256 $((Get-FileHash $Setup).Hash)"
$srv='C:\capsrv'; Remove-Item $srv -Recurse -Force -ErrorAction SilentlyContinue; if($env:SKIPMEDIA -ne "1"){ Make-Media $srv }
Start-Process python -ArgumentList "$PSScriptRoot\cap-srv.py",$srv -WindowStyle Hidden
Start-Process pwsh -ArgumentList '-NoProfile','-File',"$PSScriptRoot\cap-cursor.ps1" -WindowStyle Hidden
Start-Sleep -Seconds 3; Hide-Term
L (Prep-Desktop | Out-String)
Start-Process $Setup -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART' -Wait
$app = Join-Path $env:LOCALAPPDATA 'Programs\SDM'
$env:SDM_DATA_DIR = Join-Path $env:RUNNER_TEMP 'data-cap'
$dl = Join-Path $env:USERPROFILE 'Downloads'
function Start-Sdm { $script:p = Start-Process "$app\sdm.exe" -PassThru; Start-Sleep -Seconds 8; Hide-Term; [CapU]::MoveWindow($script:p.MainWindowHandle,60,40,1500,900,$true) | Out-Null; Start-Sleep 1 }
function Dismiss-First { $null = Click-In 'Get ready for video downloads' 'Not now'; Start-Sleep 1.5; $null = Click-In 'Add SDM to your browser' 'Close'; Start-Sleep 1.5 }
function Click-In($winName,$name){ $winName=Tr $winName; $name=Tr $name; $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($w in $root.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$winName)))){ $e=$w.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$name))); if($e){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 0){ Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); return $true } } }; return $false }

function Win-Exists($t){ $t=Tr $t; $root=[System.Windows.Automation.AutomationElement]::RootElement; return [bool]($root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$t)))) }
Start-Sdm
Snap "$full\e0_launch.png"; L (Dump-Ui 'e0' | Out-String)
Start-Sleep 3
$r1 = Click-In 'Get ready for video downloads' 'Not now'; L "not now: $r1"; Start-Sleep 3
Snap "$full\e1_after_notnow.png"; L (Dump-Ui 'e1' | Out-String)
$r2 = Click-In 'Add SDM to your browser' 'Close'; L "close: $r2"; Start-Sleep 2
Snap "$full\e2_after_close.png"
$a=UIAClickName 'View'; L "view: $a"; Start-Sleep 2; Snap "$full\e3_view.png"
$a=UIAClickName 'Interface size'; L "isize: $a"; Start-Sleep 2; Snap "$full\e4_isize.png"; L (Dump-Ui 'e4' | Out-String)
$a=UIAClickName '150%'; L "150: $a"; Start-Sleep 6; Snap "$full\e5_150.png"
$ws.SendKeys('{ESC}'); Start-Sleep 1
Set-Clipboard -Value 'http://127.0.0.1:8140/slow/relaxing-tone.mp3?kbps=500'
$a=UIAClickName 'Add URL'; L "addurl: $a"; Start-Sleep 3; Snap "$full\e6_addurl.png"; L (Dump-Ui 'e6' | Out-String)
Get-Process sdm | Stop-Process -Force; Start-Sleep 3; Start-Sdm; Start-Sleep 3; Snap "$full\e7_restart.png"; L (Dump-Ui 'e7' | Out-String)
