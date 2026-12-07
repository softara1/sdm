# extras: pause/resume, drop target, About (English)
Remove-Item $env:SDM_DATA_DIR -Recurse -Force -ErrorAction SilentlyContinue
Start-Sdm; Start-Sleep 2; Pick-Lang | % { L $_ }; Kill-Sys
for($w=0;$w -lt 20 -and -not (Win-Exists 'Get ready for video downloads');$w++){ Start-Sleep 1 }
Start-Sleep 1; $null = Click-In 'Get ready for video downloads' 'Not now'; Start-Sleep 2
for($w=0;$w -lt 6 -and -not (Win-Exists 'Add SDM to your browser');$w++){ Start-Sleep 1 }
$null = Click-In 'Add SDM to your browser' 'Close'; Start-Sleep 1.5
[CapU]::MoveWindow($script:p.MainWindowHandle,20,20,1880,1040,$true) | Out-Null; Start-Sleep 1
function Prog-Dump($tag){ $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($w in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ if($w.Current.Name -match '^\d+%|Paused|^\d+'){ $o=@(); foreach($e in $w.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ try{ if($e.Current.Name){ $o+="$($e.Current.ControlType.ProgrammaticName -replace 'ControlType\.',''):$($e.Current.Name)" } }catch{} }; L "PROG $tag [$($w.Current.Name)] : $($o -join ' | ')" } } }
# ---- x1 pause / resume ----
Rec-Start "$full\scene_x1_pause.mp4" 60
Cur-Move 700 500 400; Start-Sleep 1
Add-Url 'http://127.0.0.1:8140/slow/sample-video.mp4?kbps=150'
$null = Click-In 'Download File Info' 'Start Download'; Start-Sleep 2; Strays; Start-Sleep 5
Snap "$full\x1_pause_a.png"; Prog-Dump 'a'; Start-Sleep 1
$r=Click-Prog 'Pause'; L "pause clicked: $r"; Start-Sleep 1.5; Snap "$full\x1_pause_b.png"; Prog-Dump 'b'; Start-Sleep 4; Snap "$full\x1_pause_c.png"
$r=Click-Prog 'Resume'; L "resume clicked: $r"; Start-Sleep 1.5; Snap "$full\x1_pause_d.png"; Prog-Dump 'd'; Start-Sleep 4; Snap "$full\x1_pause_e.png"
$t=0; while(-not (Win-Exists 'Download complete') -and $t -lt 120){ Start-Sleep 2; $t+=2 }; Start-Sleep 2; Snap "$full\x1_pause_f.png"
Rec-Stop
$null = Click-In 'Download complete' 'Close'; Start-Sleep 2
# ---- x3 about ----
Rec-Start "$full\scene_x3_about.mp4" 60
Cur-Move 700 500 400; Start-Sleep 1
Cur-Click 438 71; Start-Sleep 1.5; Snap "$full\x3_about_menu.png"
$r=Click-Any 'About SDM'; L "about clicked: $r"; Start-Sleep 3; Snap "$full\x3_about_a.png"; Ctrls 'about'
if(Names-Like2 'About SDM'){ L 'About name still present' }
Start-Sleep 3; Snap "$full\x3_about_b.png"
Rec-Stop
$ws.SendKeys('{ESC}'); Start-Sleep 1; Snap "$full\x3_about_c.png"
# ---- x2 drop target ----
$docs=Join-Path $env:USERPROFILE 'Documents\Links'; New-Item $docs -ItemType Directory -Force | Out-Null
"http://127.0.0.1:8140/files/report-sample.pdf`r`nhttp://127.0.0.1:8140/files/photo-sample.jpg`r`nhttp://127.0.0.1:8140/files/archive-sample.zip" | Set-Content "$docs\links.txt" -Encoding ascii
Rec-Start "$full\scene_x2_drop.mp4" 60
Cur-Move 700 500 400; Start-Sleep 1
$r=Tasks-Item 'Show drop target'; Start-Sleep 3; Snap "$full\x2_drop_a.png"
$dr=$null; $root=[System.Windows.Automation.AutomationElement]::RootElement
foreach($w in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ if($w.Current.Name -eq 'SDM drop target'){ $dr=$w.Current.BoundingRectangle } }
L "drop rect: $dr"
Start-Process explorer.exe $docs; Start-Sleep 5
$sh=New-Object -ComObject Shell.Application; foreach($w2 in @($sh.Windows())){ try{ if($w2.LocationURL -match 'Links'){ $w2.Left=120; $w2.Top=520; $w2.Width=900; $w2.Height=480 } }catch{} }
Start-Sleep 2; Snap "$full\x2_drop_b.png"
$item=$null; foreach($e in $root.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::ListItem)))){ try{ if($e.Current.Name -match '^links'){ $item=$e.Current.BoundingRectangle; break } }catch{} }
L "item rect: $item"
if($item -and $dr){ $ix=[int]($item.X+$item.Width/2); $iy=[int]($item.Y+$item.Height/2); $dx=[int]($dr.X+$dr.Width/2); $dy=[int]($dr.Y+$dr.Height/2)
  Cur-Move $ix $iy 700; Start-Sleep 1; [CapU]::mouse_event(2,0,0,0,[UIntPtr]::Zero); Start-Sleep 0.4
  Cur-Move ($ix+30) ($iy-30) 300; Cur-Move $dx $dy 1200; Start-Sleep 1; Snap "$full\x2_drop_c.png"; [CapU]::mouse_event(4,0,0,0,[UIntPtr]::Zero); Start-Sleep 3; Snap "$full\x2_drop_d.png"; Ctrls 'afterdrop'; Start-Sleep 3; Snap "$full\x2_drop_e.png" }
Rec-Stop
Close-Explorers
Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force
