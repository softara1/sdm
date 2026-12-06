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
Install-Final $Setup | % { L $_ }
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
function Dismiss-First { Pick-Lang | % { L $_ }; Kill-Sys; $null = Click-In 'Get ready for video downloads' 'Not now'; Start-Sleep 1.5; $null = Click-In 'Add SDM to your browser' 'Close'; Start-Sleep 1.5 }
function Pick-App($names){ foreach($n in $names){ $root=[System.Windows.Automation.AutomationElement]::RootElement; $e=$root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$n))); if($e){ $r=$e.Current.BoundingRectangle; L "pick $n at $($r.X),$($r.Y) $($r.Width)x$($r.Height)"; if($r.Width -gt 0){ Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); Start-Sleep 1.2; foreach($b in 'Just once','Once'){ $e2=$root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$b))); if($e2){ $r2=$e2.Current.BoundingRectangle; Cur-Click ([int]($r2.X+$r2.Width/2)) ([int]($r2.Y+$r2.Height/2)); L "clicked $b"; return $true } }; return $true } } }; L 'chooser app not found'; return $false }
function Click-In($winName,$name){ $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($w in $root.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$winName)))){ $e=$w.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$name))); if($e){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 0){ Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); return $true } } }; return $false }
# first launch: set 150% via View > Interface size
Start-Sdm; Start-Sleep 3; Dismiss-First
Kill-Sys
[CapU]::MoveWindow($script:p.MainWindowHandle,60,40,1500,900,$true) | Out-Null; Start-Sleep 2
$ws.SendKeys('{ESC}'); Kill-Sys; Snap "$full\base_150.png"
function Click-Any($name){ $root=[System.Windows.Automation.AutomationElement]::RootElement; $e=$root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$name))); if($e){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 0){ Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); return $true } }; return $false }
Start-Sleep 1
# dump View menu
Cur-Click 234 81; Start-Sleep 1.2; Snap "$full\p_view.png"
$root=[System.Windows.Automation.AutomationElement]::RootElement
foreach($e in $root.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.ControlType.ProgrammaticName -match 'MenuItem'){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 0){ L "menu: $($e.Current.Name) at $([int]$r.X),$([int]$r.Y) $([int]$r.Width)x$([int]$r.Height)" } } }
foreach($nm in 'Interface size','Interface Size','Zoom','Scale'){ if(Click-Any $nm){ L "clicked $nm"; Start-Sleep 1.2; break } }
Snap "$full\p_view2.png"
foreach($e in $root.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.ControlType.ProgrammaticName -match 'MenuItem'){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 0){ L "menu2: $($e.Current.Name) at $([int]$r.X),$([int]$r.Y)" } } }
$sel=$false
foreach($e in $root.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.Name -eq '200%'){ $r=$e.Current.BoundingRectangle; L "found 200% $($e.Current.ControlType.ProgrammaticName) at $([int]$r.X),$([int]$r.Y) $([int]$r.Width)x$([int]$r.Height)"; if($r.Width -gt 0 -and -not $sel){ try { $e.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke(); L 'invoked 200%'; $sel=$true } catch { Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); L 'clicked 200% by mouse'; $sel=$true } } } }
Start-Sleep 3; Snap "$full\p_after200.png"
$ws.SendKeys('{ESC}'); Start-Sleep 1
$ws.SendKeys('^{ADD}'); Start-Sleep 2; Snap "$full\p_ctrlplus1.png"; $ws.SendKeys('^{ADD}'); Start-Sleep 2; $ws.SendKeys('^{ADD}'); Start-Sleep 2; $ws.SendKeys('^{ADD}'); Start-Sleep 3; Snap "$full\p_ctrlplus4.png"
[CapU]::MoveWindow($script:p.MainWindowHandle,20,20,1880,1040,$true) | Out-Null; Start-Sleep 2
Snap "$full\p_main200.png"
Cur-Click 89 81; Start-Sleep 1; Snap "$full\p_tasks200.png"
$ws.SendKeys('{ESC}')
Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force
