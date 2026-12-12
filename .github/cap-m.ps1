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
Start-Sdm; Start-Sleep 3; Dismiss-First
Kill-Sys
[CapU]::MoveWindow($script:p.MainWindowHandle,20,20,1880,1040,$true) | Out-Null; Start-Sleep 2
$ws.SendKeys('{ESC}'); Kill-Sys; Snap "$full\base_150.png"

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
Cur-Move 700 500 400; Start-Sleep 1
Hide-Term
foreach($f in 'report-sample.pdf','photo-sample.jpg','archive-sample.zip','data-backup.7z'){ Fast-Dl $f }
Start-Sleep 2; Strays; for($k=0;$k -lt 3;$k++){ $null = Click-In 'Enter new address to download' 'Cancel'; Start-Sleep 1 }; Snap "$full\m_list.png"
# row context menu
Rec-Start "$full\scene_17_context.mp4" 60
Cur-RClick 400 300; Start-Sleep 1; Snap "$full\m_ctx_a.png"; $cm=@(MenuRects); L ("CTX: " + (($cm | % { $_[0] + '@' + $_[1] + ',' + $_[2] }) -join ' | '))
foreach($it in $cm){ Cur-Move $it[1] $it[2] 300; Start-Sleep 0.4 }; Snap "$full\m_ctx_b.png"
$ws.SendKeys('{ESC}'); Start-Sleep 1
Rec-Stop
foreach($cand in 'Properties','File properties','Checksum','Calculate checksum','Verify checksum','Extract','Open File Properties'){
  Cur-RClick 400 300; Start-Sleep 1
  if(Click-Any $cand){ Start-Sleep 3; Snap "$full\m_ctx_$($cand -replace ' ','').png"; Ctrls $cand; $ws.SendKeys('{ESC}'); Start-Sleep 1; $null = Click-Any 'Cancel'; Start-Sleep 1 } else { L "ctx item $cand not found"; $ws.SendKeys('{ESC}'); Start-Sleep 1 }
}

foreach($pair in @(@('Verify checksum...',205),@('Extract',222))){
  $tag=($pair[0] -replace '[^A-Za-z]','')
  Rec-Start "$full\scene_19_$tag.mp4" 60
  $ws.SendKeys('{ESC}'); Start-Sleep 1; Cur-Click 900 600; Start-Sleep 1; Cur-RClick 400 $pair[1]; Start-Sleep 1.5; Snap "$full\m19_${tag}_menu.png"; $hit=@(MenuRects) | ? { $_[0] -like "$($pair[0].TrimEnd('.'))*" } | Select-Object -First 1; if(-not $hit){ $off=if($tag -eq 'Extract'){248}else{226}; $hit=@('x',493,($pair[1]+$off)); L "coord fallback $tag $($hit[2])" }
  if($hit){ Cur-Click $hit[1] $hit[2]; Start-Sleep 3; Snap "$full\m19_${tag}_a.png"; if($tag -eq 'Extract'){ Start-Sleep 4; L ('extract result: ' + ((Get-ChildItem $dl -Recurse -File | % { $_.FullName.Substring($dl.Length) + ' ' + $_.Length }) -join ' | ')); Start-Process explorer.exe $dl; Start-Sleep 5; Snap "$full\m19_Extract_explorer.png"; $sh=New-Object -ComObject Shell.Application; foreach($w in @($sh.Windows())){ try { $w.Quit() } catch {} } }; if($tag -eq 'Verifychecksum'){ $h=(Get-FileHash ((Get-ChildItem $dl -Recurse -Filter photo-sample.jpg | Select-Object -First 1).FullName) -Algorithm SHA256).Hash.ToLower(); Set-Clipboard -Value $h; $ws.SendKeys('^v'); Start-Sleep 1.5; Snap "$full\m19_${tag}_typed.png"; $null = Click-In 'Verify checksum' 'Verify'; Start-Sleep 3; Snap "$full\m19_${tag}_result.png" }; Ctrls $tag; L (Dump-Ui $tag | Out-String); Start-Sleep 3; Snap "$full\m19_${tag}_b.png" } else { L "no $($pair[0])"; Snap "$full\m19_${tag}_none.png" }
  Rec-Stop; $ws.SendKeys('{ESC}'); $null = Click-Any 'Cancel'; Start-Sleep 1
}
# export / import
foreach($sub in 'Export','Import'){
  Rec-Start "$full\scene_17_$sub.mp4" 60
  Cur-Click 70 71; Start-Sleep 1; $null = Click-Any $sub; Start-Sleep 1.5; Snap "$full\m_${sub}_a.png"; $its=@(MenuRects); L "$sub items: $(($its | % { $_[0] + '@' + $_[1] + ',' + $_[2] }) -join ' | ')"
  $first=$its | ? { $_[0] -like 'From*' -or $_[0] -like 'To*' -or $_[0] -like '*text*' } | Select-Object -First 1
  if($first){ Cur-Click $first[1] $first[2]; Start-Sleep 3; Snap "$full\m_${sub}_b.png"; Ctrls "$sub dlg"; if($sub -eq "Export"){ Set-Clipboard -Value "C:\capseed\sdm-export.txt"; $ws.SendKeys("^v"); Start-Sleep 1; Snap "$full\m_Export_c.png"; $ws.SendKeys("{ENTER}"); Start-Sleep 3; Snap "$full\m_Export_d.png" } else { $ws.SendKeys("{ESC}") }; Start-Sleep 1; $null = Click-Any 'Cancel' }
  $ws.SendKeys('{ESC}{ESC}'); Start-Sleep 1
  Rec-Stop
}
# tray
Cur-Click 360 71; Start-Sleep 1; $null = Click-Any 'Tray icon'; Start-Sleep 2; Snap "$full\m_tray_a.png"
$null = Click-Any 'Minimize'
$ws.SendKeys('%{F4}'); Start-Sleep 3; Snap "$full\m_tray_b.png"
Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force
# r2
# r3
# r4
# r5
# r6
# r7
# r8
# m rerun
# w2m
