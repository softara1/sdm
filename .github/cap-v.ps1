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
Start-Sleep 1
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
  $r1=Click-In 'Download complete' 'Open folder'; if(-not $r1){ $r1=Click-In 'Download complete' 'Open Folder' }; L "$tag open folder: $r1"; Start-Sleep 8; Snap "$full\scene_05_${tag}_folder.png"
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
function Tasks-Item($it){ Cur-Click 70 71; Start-Sleep 1; Ctrls "tasksmenu $it"; $r=Click-Any $it; L "Tasks-Item $it : $r"; return $r }
Cur-Move 700 500 400; Start-Sleep 1
function Ctrl-Dump($tag){ $root=[System.Windows.Automation.AutomationElement]::RootElement; $o=@(); foreach($w in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ if($w.Current.ProcessId -eq $script:p.Id -and $w.Current.Name -match 'ideo|\u0641\u064a\u062f\u064a\u0648|Download|\u062a\u0646\u0632\u064a\u0644'){ foreach($e in $w.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ try{ $n=$e.Current.Name; if($n){ $r=$e.Current.BoundingRectangle; $o += "$($e.Current.ControlType.ProgrammaticName -replace 'ControlType.',''):$n@$([int]$r.X),$([int]$r.Y)" } }catch{} } } }; L "dump $tag : $(($o | select -First 60) -join ' | ')" }
if((Get-Content "$PSScriptRoot\cap-mode.txt" -ErrorAction SilentlyContinue) -match 'y'){ . "$PSScriptRoot\cap-y-body.ps1"; return }
if((Get-Content "$PSScriptRoot\cap-mode.txt" -ErrorAction SilentlyContinue) -match 'x'){ . "$PSScriptRoot\cap-x-body.ps1"; return }
# ---- scene v1: first start, language, helpers panel, real install ----
Remove-Item $env:SDM_DATA_DIR -Recurse -Force -ErrorAction SilentlyContinue
Rec-Start "$full\scene_v1_helpers.mp4" 240
function Names-Like2($pat){ $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($e in $root.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ try{ if($e.Current.Name -match $pat){ return $true } }catch{} }; return $false }
Start-Sdm; Start-Sleep 2; Pick-Lang | % { L $_ }; Kill-Sys
for($w=0;$w -lt 20 -and -not (Win-Exists 'Get ready for video downloads');$w++){ Start-Sleep 1 }
Start-Sleep 2; Snap "$full\v1_helpers_a.png"
Cur-Move 900 540 500; Start-Sleep 1
$yy = Click-In 'Get ready for video downloads' 'Yes, download them (recommended)'; L "helpers yes: $yy"
for($w=0;$w -lt 60;$w++){ Start-Sleep 2; if($w -in 1,4,8){ Snap "$full\v1_helpers_w$w.png" } ; if((Get-ChildItem "$env:SDM_DATA_DIR\tools" -Recurse -Filter ffmpeg.exe -ErrorAction SilentlyContinue) -and (Get-ChildItem "$env:SDM_DATA_DIR\tools" -Recurse -Filter yt-dlp.exe -ErrorAction SilentlyContinue)){ Start-Sleep 3; break }; if((Names-Like2 'could not be')){ L 'helper error, try again'; $null = Click-In 'Get ready for video downloads' 'Try again' } }
L "helpers waited $($w*2)s"
Start-Sleep 3; Snap "$full\v1_helpers_done.png"; $null = Click-In 'Get ready for video downloads' 'Close'; Start-Sleep 2
L ("helper files: " + ((Get-ChildItem $env:LOCALAPPDATA,$env:APPDATA,$env:SDM_DATA_DIR -Recurse -File -ErrorAction SilentlyContinue | ? { $_.Name -match '^(yt-dlp|ffmpeg)' -and $_.FullName -notmatch 'Chocolatey' } | % { "$($_.FullName) $($_.Length)" }) -join ' | '))
Start-Sleep 2
for($w=0;$w -lt 5 -and -not (Win-Exists 'Add SDM to your browser');$w++){ Start-Sleep 1 }
Snap "$full\v1_browser_dialog.png"; Start-Sleep 3
Rec-Stop
$null = Click-In 'Add SDM to your browser' 'Close'; Start-Sleep 1
[CapU]::MoveWindow($script:p.MainWindowHandle,20,20,1880,1040,$true) | Out-Null
# ---- local pages ----
$web='C:\capweb'; New-Item $web -ItemType Directory -Force | Out-Null
Copy-Item "$PSScriptRoot\test\clip.mp4" $web -Force; Copy-Item "$web\clip.mp4" "$web\clip2.mp4" -Force
$st='body{margin:0;background:#fff;font:18px Segoe UI,sans-serif} h2{position:absolute;left:200px;top:30px;margin:0} video{position:absolute;top:100px;background:#000}'
"<!doctype html><meta charset=utf-8><title>Sample video</title><style>$st</style><h2>Sample video</h2><video src=clip.mp4 style=left:200px width=960 height=540 controls></video>" | Set-Content "$web\video.html" -Encoding utf8
"<!doctype html><meta charset=utf-8><title>Two videos</title><style>$st</style><h2>Two videos</h2><video src=clip.mp4 style=left:60px width=800 height=450 controls></video><video src=clip2.mp4 style=left:900px width=800 height=450 controls></video>" | Set-Content "$web\playlist.html" -Encoding utf8
'import http.server, os, sys
os.chdir(sys.argv[1]); http.server.ThreadingHTTPServer(("127.0.0.1",8123),http.server.SimpleHTTPRequestHandler).serve_forever()' | Set-Content "$env:RUNNER_TEMP\srv8123.py" -Encoding ascii
Start-Process python -ArgumentList "$env:RUNNER_TEMP\srv8123.py",$web -WindowStyle Hidden; Start-Sleep 3
& "$app\sdm-nmhost.exe" --register 2>&1 | % { L "register: $_" }
$chrome=$null
try { $lk = Invoke-RestMethod 'https://googlechromelabs.github.io/chrome-for-testing/last-known-good-versions-with-downloads.json'; $u = ($lk.channels.Stable.downloads.chrome | ? platform -eq 'win64').url; Invoke-WebRequest $u -OutFile "$env:RUNNER_TEMP\cft.zip"; Expand-Archive "$env:RUNNER_TEMP\cft.zip" "$env:RUNNER_TEMP\cft" -Force; $chrome=(Get-ChildItem "$env:RUNNER_TEMP\cft" -Recurse -Filter chrome.exe | Select-Object -First 1).FullName } catch { L "cft failed: $_" }
L "chrome: $chrome"

function Chrome-Open($url){ Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep 2; $ud="$env:RUNNER_TEMP\ud-v"; Remove-Item $ud -Recurse -Force -ErrorAction SilentlyContinue
  Start-Process $chrome -ArgumentList @("--user-data-dir=$ud","--no-first-run","--no-default-browser-check","--test-type","--disable-infobars","--no-sandbox","--remote-debugging-port=9222","--disable-features=DisableLoadExtensionCommandLineSwitch,Translate,ChromeForTestingInfobar","--force-renderer-accessibility","--load-extension=$app\extension\chromium","--window-position=0,0","--window-size=1920,1040","--lang=$(if($env:CAP_LANG -eq 'ar'){'ar'}else{'en-US'})",$url) }
function Names-Like($pat){ $root=[System.Windows.Automation.AutomationElement]::RootElement; $o=@(); foreach($e in $root.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ try{ $n=$e.Current.Name; if($n -match $pat){ $r=$e.Current.BoundingRectangle; $o += "$($e.Current.ControlType.ProgrammaticName):$n@$([int]$r.X),$([int]$r.Y) $([int]$r.Width)x$([int]$r.Height)" } }catch{} }; return ($o | select -First 25) -join ' | ' }

function Pick-Item($pat){ $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($w in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ if($w.Current.Name -like '*Download video from a page*' -or $w.Current.Name -like "*$(Tr 'Download video from a page')*"){ foreach($e in $w.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::ListItem)))){ if($e.Current.Name -match $pat){ $r=$e.Current.BoundingRectangle; Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); return $true } } } }; return $false }
function Video-Scene($page,$tag,$pick,$bx,$by,$folder){
  Rec-Start "$full\scene_${tag}.mp4" 240
  Chrome-Open "http://127.0.0.1:8140/$page"
  Start-Sleep 9
  Cur-Move 700 400 500; Start-Sleep 1; Cur-Move 760 420 300; Start-Sleep 1
  Cur-Move $bx $by 500; Start-Sleep 1.2; Snap "$full\${tag}_hover.png"
  Cur-Click $bx $by; Start-Sleep 2
  for($w=0;$w -lt 20 -and -not (Win-Exists 'Download video from a page');$w++){ Start-Sleep 1 }
  L "$tag dialog shown: $(Win-Exists 'Download video from a page')"
  for($w=0;$w -lt 60 -and -not (Names-Like2 'MP3 VBR|Two videos \(2\)');$w++){ Start-Sleep 1 }
  L "$tag list after ${w}s"; Start-Sleep 3; Snap "$full\${tag}_list.png"; Ctrl-Dump "$tag list"
  Start-Sleep 1.5
  if($tag -eq 'v4_playlist'){
    if($false){ Cur-Click 1000 727; Start-Sleep 1.5; Snap "$full\${tag}_combo.png"; Ctrl-Dump "$tag combo"
    $root=[System.Windows.Automation.AutomationElement]::RootElement; $hit=$null
    foreach($e in $root.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ try{ if($e.Current.Name -match '^(Best|Highest|Original)'){ $hit=$e; break } }catch{} }
    if($hit){ $r=$hit.Current.BoundingRectangle; L "combo item $($hit.Current.Name)"; Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); Start-Sleep 1.5 } else { L 'combo: no Best item'; $ws.SendKeys('{ESC}'); Start-Sleep 1 }
    Snap "$full\${tag}_combo2.png" }
  }
  if($pick){ $row=@{'MP4'=0;'MP3 VBR'=1;'MP3 320'=2;'MP3 256'=3;'MP3 192'=4;'MP3 128'=5}[$pick]; Cur-Click 900 (352+34*$row); L "$tag pick $pick row $row"; Start-Sleep 1.5; Snap "$full\${tag}_picked.png" }
  $null = Click-In 'Download video from a page' 'Download Now'; Start-Sleep 3; Snap "$full\${tag}_dl_a.png"
  if($tag -eq 'v4_playlist'){ Start-Sleep 25; Get-ChildItem $env:SDM_DATA_DIR -Recurse -File -Include *.log,*.txt -ErrorAction SilentlyContinue | % { L "LOGFILE $($_.FullName)"; Get-Content $_.FullName -Tail 40 | % { L "  | $_" } }; Snap "$full\${tag}_err.png" }
  $t=0; while(-not (Win-Exists 'Download complete') -and $t -lt 120){ Start-Sleep 2; $t+=2 }; L "$tag complete after ${t}s: $(Win-Exists 'Download complete')"; Start-Sleep 2; Snap "$full\${tag}_dl_done.png"
  if(Win-Exists 'Download complete'){ Cur-Move 960 600 300; Start-Sleep 1
    if($folder){ $r1=Click-In 'Download complete' 'Open folder'; if(-not $r1){ $r1=Click-In 'Download complete' 'Open Folder' }; L "$tag open folder: $r1"; Start-Sleep 8; Snap "$full\${tag}_folder.png"; Close-Explorers; Start-Sleep 1 }
    $null = Click-In 'Download complete' 'Close'; Start-Sleep 2 }
  Start-Sleep 1; Snap "$full\${tag}_end.png"
  Rec-Stop
  Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force
  Get-ChildItem $dl -Recurse -File | % { L "  file: $($_.FullName.Substring($dl.Length)) $($_.Length)" }
}
Copy-Item C:\capsrv\sample-video.mp4 C:\capsrv\sample-video2.mp4 -Force
$pill = if($env:CAP_LANG -eq 'ar'){ @(1095,214) } else { @(1062,214) }
Video-Scene 'v1' 'v2_mp4' 'MP4' $pill[0] $pill[1] $true
Video-Scene 'v1' 'v3_mp3' 'MP3 192' $pill[0] $pill[1] $false
$pill2 = if($env:CAP_LANG -eq 'ar'){ @(795,214) } else { @(762,214) }
$yd=(Get-ChildItem $env:SDM_DATA_DIR -Recurse -Filter yt-dlp.exe -ErrorAction SilentlyContinue | Select-Object -First 1).FullName; L "yd exists $(Test-Path $yd)"
if($yd){ foreach($fmt in @('b[height<=1080]','b','bv*+ba/b')){ L "YTDLP fmt $fmt"; & $yd -f $fmt --no-warnings -P "$env:TEMP\ydtest" -o '%(title)s.%(ext)s' 'http://127.0.0.1:8140/v2' 2>&1 | Select-Object -Last 12 | % { L "  yd| $_" } } }
Video-Scene 'v2' 'v4_playlist' $null $pill2[0] $pill2[1] $true
Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force
