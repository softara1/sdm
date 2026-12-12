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
$app = Join-Path $env:LOCALAPPDATA 'Programs\SDM'
$env:SDM_DATA_DIR = Join-Path $env:RUNNER_TEMP 'data-cap'
$dl = Join-Path $env:USERPROFILE 'Downloads'
function Start-Sdm { $script:p = Start-Process "$app\sdm.exe" -PassThru; Start-Sleep -Seconds 8; Hide-Term; [CapU]::MoveWindow($script:p.MainWindowHandle,20,20,1880,1040,$true) | Out-Null; Start-Sleep 1 }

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
function Win-Exists($t){ $t=Tr $t; $root=[System.Windows.Automation.AutomationElement]::RootElement; return [bool]($root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$t)))) }
function Kill-Sys { Get-Process SystemProperties* -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Get-Process | ? { $_.MainWindowTitle -like 'Performance Options*' } | Stop-Process -Force -ErrorAction SilentlyContinue; Get-Process | ? { $_.MainWindowTitle -like 'System Properties*' } | Stop-Process -Force -ErrorAction SilentlyContinue; for($k=0;$k -lt 3;$k++){ if(Win-Exists 'System Properties'){ $null = Click-In 'System Properties' 'OK'; Start-Sleep 1 } } }
function Dismiss-First { Pick-Lang | % { L $_ }; Kill-Sys; $null = Click-In 'Get ready for video downloads' 'Not now'; Start-Sleep 1.5; $null = Click-In 'Add SDM to your browser' 'Close'; Start-Sleep 1.5 }
function Pick-App($names){ foreach($n in $names){ $root=[System.Windows.Automation.AutomationElement]::RootElement; $e=$root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$n))); if($e){ $r=$e.Current.BoundingRectangle; L "pick $n at $($r.X),$($r.Y) $($r.Width)x$($r.Height)"; if($r.Width -gt 0){ Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); Start-Sleep 1.2; foreach($b in 'Just once','Once'){ $e2=$root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$b))); if($e2){ $r2=$e2.Current.BoundingRectangle; Cur-Click ([int]($r2.X+$r2.Width/2)) ([int]($r2.Y+$r2.Height/2)); L "clicked $b"; return $true } }; return $true } } }; L 'chooser app not found'; return $false }
function Click-In($winName,$name){ $winName=Tr $winName; $name=Tr $name; $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($w in $root.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$winName)))){ $e=$w.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$name))); if($e){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 0){ Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); return $true } } }; return $false }
# first launch: set 150% via View > Interface size

function Close-Explorers { try { $sh=New-Object -ComObject Shell.Application; foreach($w in @($sh.Windows())){ try { $w.Quit() } catch {} } } catch {}; Get-Process explorer | ? { $_.MainWindowTitle } | % { $_.CloseMainWindow() | Out-Null } }
function Cycle([string]$tag,[string]$file,[int]$mb){
  $kbps=[Math]::Max(5,[int]((Get-Item "C:\capsrv\$file").Length/1KB/10)); Set-Clipboard -Value "http://127.0.0.1:8140/slow/${file}?kbps=${kbps}"
  Kill-Sys; $null = Click-In 'Add SDM to your browser' 'Close'
  Rec-Start "$full\scene_05_$tag.mp4" 60
  Cur-Move 700 500 400; Start-Sleep 1
  for($try=0;$try -lt 3 -and -not (Win-Exists 'Download File Info');$try++){ if(-not (Win-Exists 'Enter new address to download')){ Cur-Click 94 150; for($w=0;$w -lt 8 -and -not (Win-Exists 'Enter new address to download');$w++){ Start-Sleep 0.5 } }; Start-Sleep 1; Snap "$full\scene_05_${tag}_address.png"; $null = Click-In 'Enter new address to download' 'OK'; for($w=0;$w -lt 10 -and -not (Win-Exists 'Download File Info');$w++){ Start-Sleep 0.5 } }; Start-Sleep 1; Snap "$full\scene_05_${tag}_popup.png"; if(-not (Win-Exists 'Download File Info')){ Snap "$full\scene_05_${tag}_NOPOPUP.png"; L (Dump-Ui 'nopopup' | Out-String); Cur-Click 94 150; Start-Sleep 2.5 }; Snap "$full\scene_05_${tag}_popup.png"
  if($tag -eq 'audio'){ L (Dump-App $script:p.Id 'popup audio' | Out-String) }
  $null = Click-In 'Download File Info' 'Start Download'; Start-Sleep 3
  Snap "$full\scene_05_${tag}_progress.png"
  if($tag -eq 'audio'){ L (Dump-Ui 'progress' | Out-String); L (Dump-App $script:p.Id 'progress audio' | Out-String) }
  $t=0; while(-not (Win-Exists 'Download complete') -and $t -lt 45){ Start-Sleep 1; $t++ }
  L "$tag complete dialog after ${t}s"; Start-Sleep 2; Snap "$full\scene_05_${tag}_done.png"
  if($tag -eq 'audio'){ L (Dump-Ui 'complete' | Out-String) }
  if($tag -in 'audio','video','pdf','image','docx','xlsx'){ $null = Click-In 'Download complete' 'Open'; Remove-Item "$env:APPDATA\LibreOffice\4\user\backup" -Recurse -Force -ErrorAction SilentlyContinue; Start-Sleep 3; $apps=@{pdf=@('x');image=@('x');docx=@('x');xlsx=@('x')}[$tag]; if($apps){ Cur-Click 852 411; Start-Sleep 1.5; Snap "$full\scene_05_${tag}_chooser2.png"; Cur-Click 1061 822 }; Start-Sleep $(if($tag -in 'docx','xlsx'){18}else{6}); if($tag -in 'pdf','docx','xlsx'){ $ws.SendKeys('#{UP}'); Start-Sleep 2 }; Snap "$full\scene_05_${tag}_opened.png"; L (Dump-Ui "opened $tag" | Out-String); Start-Sleep 2; $ws.SendKeys('{ESC}'); Get-Process soffice,soffice.bin,msedge,wmplayer,Microsoft.Media.Player,Video.UI,PhotosApp,Microsoft.Photos,mspaint,mpc-hc* -ErrorAction SilentlyContinue | Stop-Process -Force; Start-Sleep 2; if(-not (Win-Exists 'Download complete')){ L 'complete dialog gone after open' } }
  $null = Click-In 'Download complete' 'Open Folder'; Start-Sleep 4.5; Snap "$full\scene_05_${tag}_folder.png"
  Close-Explorers; Start-Sleep 1
  $null = Click-In 'Download complete' 'Close'; Start-Sleep 2
  Rec-Stop
  Get-ChildItem $dl -Recurse -File | % { L "  file: $($_.FullName.Substring($dl.Length)) $($_.Length)" }
}

function Click-Any($name){ $name=Tr $name; $root=[System.Windows.Automation.AutomationElement]::RootElement; $e=$root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$name))); if($e){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 0){ Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); return $true } }; return $false }
function Add-Url($url){ Kill-Sys; Set-Clipboard -Value ' '; Start-Sleep 1; for($try=0;$try -lt 3 -and -not (Win-Exists 'Download File Info');$try++){ if(-not (Win-Exists 'Enter new address to download')){ Cur-Click 94 150; for($w=0;$w -lt 8 -and -not (Win-Exists 'Enter new address to download');$w++){ Start-Sleep 0.5 } }; Start-Sleep 1; Set-Clipboard -Value $url; $ws.SendKeys('^a'); $ws.SendKeys('^v'); Start-Sleep 1; $null = Click-In 'Enter new address to download' 'OK'; for($w=0;$w -lt 10 -and -not (Win-Exists 'Download File Info');$w++){ Start-Sleep 0.5 } } }
function Strays { Start-Sleep 2; $n=0; while((Win-Exists 'Download File Info') -and $n -lt 3){ $null = Click-In 'Download File Info' 'Cancel'; Start-Sleep 1; $n++ }; if($n){ L "cancelled $n stray dialogs" } }
function Click-Prog($name){ $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($w in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ if($w.Current.Name -match '^\d+%'){ $e=$w.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$name))); if($e){ $r=$e.Current.BoundingRectangle; Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); return $true } else { L "no $name in $($w.Current.Name)"; foreach($d in $w.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($d.Current.Name -and $d.Current.ControlType.ProgrammaticName -match 'Button'){ L "  btn $($d.Current.Name)" } } } } }; return $false }

function Tabs($tag){ $root=[System.Windows.Automation.AutomationElement]::RootElement; $names=@(); foreach($t in 'TabItem','TreeItem','ListItem','Button'){ $ct=[System.Windows.Automation.ControlType]::$t; foreach($e in $root.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty,$ct)))){ if($e.Current.Name -and $e.Current.ProcessId -eq $script:p.Id){ $names += "$t`:$($e.Current.Name)" } } }; L "CTRL $tag : $(($names | Select-Object -First 80) -join ' | ')" }
function MenuRects { $root=[System.Windows.Automation.AutomationElement]::RootElement; $o=@(); foreach($e in $root.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::MenuItem)))){ $r=$e.Current.BoundingRectangle; if($e.Current.Name -and $r.Width -gt 0 -and $r.Y -gt 95){ $o += ,@($e.Current.Name,[int]($r.X+$r.Width/3),[int]($r.Y+$r.Height/2)) } }; return $o }
function Menu-Tour($tag,$x,$y){ Cur-Click $x $y; Start-Sleep 1; $its=MenuRects; foreach($it in $its){ Cur-Move $it[1] $it[2] 350; Start-Sleep 0.5 }; Snap "$full\h_menu_$tag.png"; Start-Sleep 0.5; $ws.SendKeys('{ESC}'); Start-Sleep 0.8; $ws.SendKeys('{ESC}'); Start-Sleep 0.5 }
Add-Type -AssemblyName System.Windows.Forms
function Tab-Tour($tag,$tabs,$secs){ foreach($t in $tabs){ if(Click-Any $t){ Start-Sleep $secs; Snap "$full\h_${tag}_$($t -replace '[^A-Za-z]','').png" } else { L "tab $t not found" } } }

function Ctrls($tag){ $root=[System.Windows.Automation.AutomationElement]::RootElement; $names=@(); foreach($w in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ if($w.Current.ProcessId -eq $script:p.Id -and $w.Current.Name -ne 'Sudan Download Manager 1.0.0'){ foreach($e in $w.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.Name){ $names += "$($e.Current.ControlType.ProgrammaticName -replace 'ControlType\.',''):$($e.Current.Name)" } } ; L "WIN $tag : $($w.Current.Name)" } }; L "CTRL $tag : $(($names | Select-Object -First 70) -join ' | ')" }
function Fast-Dl($file){ Add-Url "http://127.0.0.1:8140/files/$file"; $null = Click-In 'Download File Info' 'Start Download'; Strays; $t=0; while(-not (Win-Exists 'Download complete') -and $t -lt 40){ Start-Sleep 1; $t++ }; $null = Click-In 'Download complete' 'Close'; Start-Sleep 1.5 }
function Ctrls($tag){ $root=[System.Windows.Automation.AutomationElement]::RootElement; $names=@(); foreach($w in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ if($w.Current.ProcessId -eq $script:p.Id -and $w.Current.Name -ne 'Sudan Download Manager 1.0.0'){ foreach($e in $w.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.Name){ $names += "$($e.Current.ControlType.ProgrammaticName -replace 'ControlType\.',''):$($e.Current.Name)" } } ; L "WIN $tag : $($w.Current.Name)" } }; L "CTRL $tag : $(($names | Select-Object -First 70) -join ' | ')" }

function Type-Edit($win,$text){ $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($w in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ if($w.Current.Name -like "*$win*"){ $e=$w.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::Edit))); if($e){ $r=$e.Current.BoundingRectangle; Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); Start-Sleep 0.5; $ws.SendKeys($text); return $true } } }; return $false }
function Tasks-Item($it){ Cur-Click 70 71; Start-Sleep 1; return (Click-Any $it) }
$want='4A80092C7818EB70ACC9812FC3BC09CEE1B80827C41F6F2A55433B9E5B626500'
$got=(Get-FileHash $Setup).Hash; L "installer sha256 $got match=$($got -eq $want)"
if($got -ne $want){ L 'WRONG INSTALLER'; exit 1 }
Cur-Move 700 500 400; Start-Sleep 1
Rec-Start "$full\scene_02_wizard.mp4" 60
$arLang=$env:CAP_LANG; $env:CAP_LANG="en"; Kill-Sys; Start-Process $Setup; Start-Sleep 6; Kill-Sys; Cur-Move 700 700 300; Snap "$full\n_wiz_0.png"; L (Dump-Ui 'wizard' | Out-String)
for($i=1;$i -le 10;$i++){
  $done=$false; Kill-Sys; if(Win-Exists 'Select Setup Language'){ Snap "$full\n_wiz_lang.png"; $null = Click-In 'Select Setup Language' 'OK'; Start-Sleep 3 }; Start-Sleep 1; L (Dump-Ui "wiz $i" | Out-String); Ctrls "wiz $i"
  foreach($b in 'Install for me only (recommended)','I accept the agreement','I accept the agreement.','&Next >','Next >','Next','Install','&Install','Finish','&Finish','Launch SDM'){ if(Click-Any $b){ L "wiz click $b"; $done=$true; Start-Sleep 3; Snap "$full\n_wiz_$i.png"; break } }
  if(-not $done){ L "no wizard button at $i"; Snap "$full\n_wiz_none_$i.png"; Start-Sleep 3 }
  if(Test-Path (Join-Path $app 'sdm.exe')){ if(-not (Get-Process 'SDM-setup','setup','*setup*' -ErrorAction SilentlyContinue)){ break } }
}
Start-Sleep 5; Snap "$full\n_wiz_end.png"
Rec-Stop
Get-Process | ? { $_.ProcessName -like '*setup*' -or $_.ProcessName -like 'sdm' } | Stop-Process -Force -ErrorAction SilentlyContinue
L "installed: $(Test-Path (Join-Path $app 'sdm.exe'))"; $env:CAP_LANG=$arLang
$k='HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\StuckRects3'; try { $v=(Get-ItemProperty $k).Settings; $v[8]=2; Set-ItemProperty $k -Name Settings -Value $v; Stop-Process -Name explorer -Force -ErrorAction SilentlyContinue; Start-Sleep 5; if(-not (Get-Process explorer -ErrorAction SilentlyContinue)){ Start-Process explorer.exe; Start-Sleep 5 }; L 'taskbar autohide off' } catch { L "taskbar setting failed: $_" }
if($env:CAP_LANG -eq "ar"){ Remove-Item $env:SDM_DATA_DIR -Recurse -Force -ErrorAction SilentlyContinue }; Start-Sdm; Start-Sleep 3; Kill-Sys; Dismiss-First
Fast-Dl 'report-sample.pdf'
foreach($u in 'sample-video.mp4?kbps=10'){ Add-Url "http://127.0.0.1:8140/slow/$u"; $null = Click-In 'Download File Info' 'Start Download'; Start-Sleep 3; $null = Click-Prog 'Hide to the notification area'; Start-Sleep 2 }
for($k=0;$k -lt 3;$k++){ $null = Click-In 'Enter new address to download' 'Cancel'; $null = Click-In 'Performance Options' 'Cancel'; $null = Click-In 'System Properties' 'OK'; Start-Sleep 1 }
$null = Click-In 'Download File Info' 'Start Download'; Start-Sleep 2
Rec-Start "$full\scene_20_tray.mp4" 60
Snap "$full\o_main.png"
[CapU]::ShowWindow($script:p.MainWindowHandle,6) | Out-Null; Start-Sleep 2
Cur-Move 960 1000 400; Start-Sleep 1; Snap "$full\o_taskbar.png"; Cur-Move 1500 1070 400; Start-Sleep 1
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
# w2o
