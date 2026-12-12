param([string]$Setup,[string]$Out='capture')
. "$PSScriptRoot\cap.ps1"
New-Item -ItemType Directory -Force $Out | Out-Null
$full=(Resolve-Path $Out).Path
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
$ws = New-Object -ComObject WScript.Shell
function L($m){ $m | Tee-Object -Append "$full\take.log" }
L "build sha256 $((Get-FileHash $Setup).Hash)"
$srv='C:\capsrv'; Remove-Item $srv -Recurse -Force -ErrorAction SilentlyContinue; Make-Media $srv
Start-Process python -ArgumentList "$PSScriptRoot\cap-srv.py",$srv -WindowStyle Hidden
Start-Process pwsh -ArgumentList '-NoProfile','-File',"$PSScriptRoot\cap-cursor.ps1" -WindowStyle Hidden
Start-Sleep -Seconds 3; Hide-Term
L (Prep-Desktop | Out-String)
Start-Process $Setup -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART' -Wait
$app = Join-Path $env:LOCALAPPDATA 'Programs\SDM'
$env:SDM_DATA_DIR = Join-Path $env:RUNNER_TEMP 'data-cap'
$dl = Join-Path $env:USERPROFILE 'Downloads'
function Start-Sdm { $script:p = Start-Process "$app\sdm.exe" -PassThru; Start-Sleep -Seconds 8; Hide-Term; [CapU]::MoveWindow($script:p.MainWindowHandle,60,40,1500,900,$true) | Out-Null; Start-Sleep 1 }
function Dismiss-First { foreach($n in 'Not now','Close'){ $null = UIAClickName $n; Start-Sleep 1.5 } }
function Click-In($winName,$name){ $winName=Tr $winName; $name=Tr $name; $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($w in $root.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$winName)))){ $e=$w.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$name))); if($e){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 0){ Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); return $true } } }; return $false }
# first launch: set 150% via View > Interface size
Start-Sdm; Dismiss-First
$null = UIAClickName 'View'; Start-Sleep 1; $null = UIAClickName 'Interface size'; Start-Sleep 1; $null = UIAClickName '150%'; Start-Sleep 3
[CapU]::MoveWindow($script:p.MainWindowHandle,60,40,1560,940,$true) | Out-Null; Start-Sleep 2
Snap "$full\base_150.png"
# ---- scene 03: main window tour ----
Rec-Start "$full\scene_03_mainwindow.mp4" 60
Cur-Move 700 500 700; Start-Sleep 1
foreach($m in 'Tasks','File','Downloads','View','Help'){ $null = UIAClickName $m; Start-Sleep 2.2; L (Dump-App $script:p.Id "menu $m" | Out-String); Cur-Move 900 700 500; Start-Sleep 1.2; $ws.SendKeys('{ESC}'); Start-Sleep 0.8; $ws.SendKeys('{ESC}'); Start-Sleep 0.5 }
Snap "$full\scene_03_end.png"
Rec-Stop
# ---- scene 04: add link popup ----
Set-Clipboard -Value 'http://127.0.0.1:8140/slow/relaxing-tone.mp3?kbps=900'
Rec-Start "$full\scene_04_addlink.mp4" 60
$null = UIAClickName 'Add URL'; Start-Sleep 2.5; Snap "$full\scene_04_addurl_dialog.png"; L (Dump-Ui 'add url' | Out-String); L (Dump-App $script:p.Id 'add url' | Out-String)
$ws.SendKeys('{ENTER}'); Start-Sleep 3; Snap "$full\scene_04_popup.png"; L (Dump-Ui 'popup' | Out-String); L (Dump-App $script:p.Id 'popup' | Out-String)
Start-Sleep 2
Rec-Stop
# the popup stays open; cancel it for now
$null = UIAClickName 'Cancel'; Start-Sleep 2
Snap "$full\scene_04_after_cancel.png"
Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force
