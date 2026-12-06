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

# file associations so Open works without chooser dialogs
New-Item -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' -Force | Out-Null
New-ItemProperty -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' -Name HideFirstRunExperience -Value 1 -PropertyType DWord -Force | Out-Null
$cls='HKCU:\Software\Classes'
function Assoc($ext,$cmd){ $pid2="SDMOpen"+$ext.TrimStart('.'); New-Item "$cls\$pid2\shell\open\command" -Force | Out-Null; Set-ItemProperty "$cls\$pid2\shell\open\command" -Name '(default)' -Value $cmd; New-Item "$cls\$ext" -Force | Out-Null; Set-ItemProperty "$cls\$ext" -Name '(default)' -Value $pid2 }
$edge=(Get-ChildItem 'C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe','C:\Program Files\Microsoft\Edge\Application\msedge.exe' -ErrorAction SilentlyContinue | Select-Object -First 1).FullName
$lo='C:\Program Files\LibreOffice\program\soffice.exe'; $paint="$env:WINDIR\System32\mspaint.exe"; $wmp='C:\Program Files\Windows Media Player\wmplayer.exe'
L "tools present: edge=$edge lo=$(Test-Path $lo) paint=$(Test-Path $paint) wmp=$(Test-Path $wmp)"
if($edge){ Assoc '.pdf' "`"$edge`" --no-first-run `"%1`"" }
if(Test-Path $paint){ Assoc '.jpg' "`"$paint`" `"%1`""; Assoc '.jpeg' "`"$paint`" `"%1`"" } elseif($edge){ Assoc '.jpg' "`"$edge`" --no-first-run `"%1`"" }
if(Test-Path $lo){ Assoc '.docx' "`"$lo`" --nologo --norestore `"%1`""; Assoc '.xlsx' "`"$lo`" --nologo --norestore `"%1`"" }
if(Test-Path $wmp){ Assoc '.mp3' "`"$wmp`" `"%1`""; Assoc '.mp4' "`"$wmp`" `"%1`"" }
New-Item 'HKCU:\Software\Microsoft\MediaPlayer\Preferences' -Force | Out-Null
foreach($n in 'AcceptedEULA','FirstRun','AcceptedPrivacyStatement','DisableLicenseRefresh'){ New-ItemProperty 'HKCU:\Software\Microsoft\MediaPlayer\Preferences' -Name $n -Value $(if($n -eq 'FirstRun'){0}else{1}) -PropertyType DWord -Force | Out-Null }
New-Item 'HKCU:\Software\Microsoft\MediaPlayer\Setup\UserOptions' -Force | Out-Null
New-ItemProperty 'HKCU:\Software\Microsoft\MediaPlayer\Setup\UserOptions' -Name DesktopShortcut -Value 'no' -PropertyType String -Force | Out-Null
function Win-Exists($t){ $root=[System.Windows.Automation.AutomationElement]::RootElement; return [bool]($root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$t)))) }
function Kill-Sys { for($k=0;$k -lt 3;$k++){ if(Win-Exists 'System Properties'){ $null = Click-In 'System Properties' 'OK'; Start-Sleep 1 } } }
function Dismiss-First { Kill-Sys; $null = Click-In 'Get ready for video downloads' 'Not now'; Start-Sleep 1.5; $null = Click-In 'Add SDM to your browser' 'Close'; Start-Sleep 1.5 }
function Pick-App($names){ foreach($n in $names){ $root=[System.Windows.Automation.AutomationElement]::RootElement; $e=$root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$n))); if($e){ $r=$e.Current.BoundingRectangle; L "pick $n at $($r.X),$($r.Y) $($r.Width)x$($r.Height)"; if($r.Width -gt 0){ Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); Start-Sleep 1.2; foreach($b in 'Just once','Once'){ $e2=$root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$b))); if($e2){ $r2=$e2.Current.BoundingRectangle; Cur-Click ([int]($r2.X+$r2.Width/2)) ([int]($r2.Y+$r2.Height/2)); L "clicked $b"; return $true } }; return $true } } }; L 'chooser app not found'; return $false }
function Click-In($winName,$name){ $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($w in $root.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$winName)))){ $e=$w.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$name))); if($e){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 0){ Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); return $true } } }; return $false }
Cur-Move 700 500 400; Start-Sleep 1
$got=(Get-FileHash $Setup).Hash; L "installer sha256 $got match=$($got -eq '4A80092C7818EB70ACC9812FC3BC09CEE1B80827C41F6F2A55433B9E5B626500')"
Start-Sdm; Start-Sleep 3; Kill-Sys; Dismiss-First
Fast-Dl 'report-sample.pdf'
foreach($u in 'sample-video.mp4?kbps=10'){ Add-Url "http://127.0.0.1:8140/slow/$u"; $null = Click-In 'Download File Info' 'Start Download'; Start-Sleep 3; $null = Click-Prog 'Hide to the notification area'; Start-Sleep 2 }
Rec-Start "$full\scene_20_tray.mp4" 60
Snap "$full\o_main.png"
[CapU]::ShowWindow($script:p.MainWindowHandle,6) | Out-Null; Start-Sleep 2
Cur-Move 960 1075 400; Start-Sleep 2; Snap "$full\o_taskbar.png"
Cur-Move 1740 1056 500; Start-Sleep 2; Snap "$full\o_hover.png"
Cur-RClick 1740 1056; Start-Sleep 2; Snap "$full\o_menu_a.png"; L (Dump-Ui 'tray menu' | Out-String)
$its=@(MenuRects); L ("tray items: " + (($its | % { $_[0] + '@' + $_[1] + ',' + $_[2] }) -join ' | '))
foreach($it in $its){ if($it[2] -gt 400){ Cur-Move $it[1] $it[2] 300; Start-Sleep 0.5 } }
Start-Sleep 1; Snap "$full\o_menu_b.png"
$ws.SendKeys('{ESC}'); Start-Sleep 1
Cur-Click 1740 1056; Start-Sleep 3; Snap "$full\o_restored.png"
Start-Sleep 2
Rec-Stop
Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force
