# extras: pause/resume, drop target, About (English)
Remove-Item $env:SDM_DATA_DIR -Recurse -Force -ErrorAction SilentlyContinue
Start-Sdm; Start-Sleep 2; Pick-Lang | % { L $_ }; Kill-Sys
for($w=0;$w -lt 20 -and -not (Win-Exists 'Get ready for video downloads');$w++){ Start-Sleep 1 }
Start-Sleep 1; $null = Click-In 'Get ready for video downloads' 'Not now'; Start-Sleep 2
for($w=0;$w -lt 6 -and -not (Win-Exists 'Add SDM to your browser');$w++){ Start-Sleep 1 }
$null = Click-In 'Add SDM to your browser' 'Close'; Start-Sleep 1.5
[CapU]::MoveWindow($script:p.MainWindowHandle,20,20,1880,1040,$true) | Out-Null; Start-Sleep 1
function Prog-Dump($tag){ $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($w in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ if($w.Current.Name -match '^\d+%|Paused|^\d+'){ $o=@(); foreach($e in $w.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ try{ if($e.Current.Name){ $o+="$($e.Current.ControlType.ProgrammaticName -replace 'ControlType\.',''):$($e.Current.Name)" } }catch{} }; L "PROG $tag [$($w.Current.Name)] : $($o -join ' | ')" } } }

function MenuRects { $o=@(); try{ $root=[System.Windows.Automation.AutomationElement]::RootElement; $col=$root.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::MenuItem))); foreach($e in $col){ try{ $r=$e.Current.BoundingRectangle; if($e.Current.Name -and $r.Width -gt 0 -and $r.Y -gt 95){ $o += ,@($e.Current.Name,[int]($r.X+$r.Width/3),[int]($r.Y+$r.Height/2)) } }catch{} } }catch{}; return $o }
function Menu-Top($n){ $root=[System.Windows.Automation.AutomationElement]::RootElement; $o=@(); foreach($e in $root.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::MenuItem)))){ try{ $r=$e.Current.BoundingRectangle; if($r.Y -lt 95 -and $r.Y -gt 30 -and $r.Width -gt 0 -and $e.Current.Name -ne 'System'){ $o += ,@([int]($r.X+$r.Width/2),[int]($r.Y+$r.Height/2),$r.X) } }catch{} }; $res=$null; if($o -and @($o).Count -ge ($n-1)){ $o=@($o | Sort-Object { $_[2] }); $res=$o[$n-2] }; if(-not $res){ $res=@(@{5=360;6=438}[$n],71) }; return $res }
$MC=@{'Always dark'=@(460,380);'Theme'=@(434,424);'Language...'=@(456,618);'Classic'=@(812,424);'Native'=@(812,468);'High contrast'=@(812,512);'Metro'=@(812,574);'Luna'=@(812,706);'Aero'=@(812,750);'Aqua'=@(812,794)}
function Menu-Click($name){ if($MC.ContainsKey($name)){ Cur-Click $MC[$name][0] $MC[$name][1]; return $true }; L "no coords: $name"; return $false }
function View-Open { $v=Menu-Top 5; Cur-Click $v[0] $v[1]; Start-Sleep 1.2 }
# ---- x5 language ----
Rec-Start "$full\scene_x5_language.mp4" 60
Cur-Move 700 500 400; Start-Sleep 1
View-Open; $null = Menu-Click 'Language...'; Start-Sleep 3; Snap "$full\x5_list.png"
$root=[System.Windows.Automation.AutomationElement]::RootElement
$wd=[BitConverter]::ToUInt32([BitConverter]::GetBytes([int]-360),0); Cur-Move 960 640 500; Start-Sleep 1; try{ [CapU]::mouse_event(0x800,0,0,$wd,[UIntPtr]::Zero) }catch{ L "wheel fail $_" }; Start-Sleep 1.5; try{ [CapU]::mouse_event(0x800,0,0,$wd,[UIntPtr]::Zero) }catch{}; Start-Sleep 1.5; Snap "$full\x5_scrolled.png"
$ws.SendKeys('French'); Start-Sleep 2; Snap "$full\x5_search.png"
$hit=$null; foreach($w in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ if($w.Current.Name -eq 'Language'){ foreach($e in $w.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::ListItem)))){ if($e.Current.Name -match 'French|Fran'){ $hit=$e; break } } } }
if($hit){ $rr=$hit.Current.BoundingRectangle; L "lang item $($hit.Current.Name)"; Cur-Click ([int]($rr.X+$rr.Width/2)) ([int]($rr.Y+$rr.Height/2)); Start-Sleep 1.5; Snap "$full\x5_picked.png" } else { L 'no French item' }
$null = Click-In 'Language' 'OK'; Start-Sleep 4; Snap "$full\x5_french.png"; Start-Sleep 2
Ctrls 'french'
View-Open; $null = Menu-Click 'Language...'; Start-Sleep 3; Snap "$full\x5_list2.png"
$ws.SendKeys('English'); Start-Sleep 2
$hit=$null; foreach($w in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ if($w.Current.Name -match 'Language|Langue'){ foreach($e in $w.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::ListItem)))){ if($e.Current.Name -match 'English|anglais'){ $hit=$e; break } } } }
if($hit){ $rr=$hit.Current.BoundingRectangle; L "eng item $($hit.Current.Name)"; Cur-Click ([int]($rr.X+$rr.Width/2)) ([int]($rr.Y+$rr.Height/2)); Start-Sleep 1.5 } else { L 'no English item' }
$null = Click-In 'Language' 'OK'; $null = Click-In 'Langue' 'OK'; Start-Sleep 4; Snap "$full\x5_back.png"; Start-Sleep 2
Rec-Stop
# ---- x4 themes and dark mode (minimal: dark on/off, Native, back to Classic) ----
Rec-Start "$full\scene_x4_themes.mp4" 60
Cur-Move 700 500 400; Start-Sleep 2; Snap "$full\x4_a.png"
View-Open; Snap "$full\x4_viewmenu.png"; $r=Menu-Click 'Always dark'; L "dark click $r"; Start-Sleep 4; Snap "$full\x4_dark_on.png"
View-Open; $null = Menu-Click 'Theme'; Start-Sleep 1.5; Snap "$full\x4_theme_sub.png"; $r=Menu-Click 'Native'; L "theme Native $r"; Start-Sleep 4; Snap "$full\x4_theme_1.png"
View-Open; Start-Sleep 1; Snap "$full\x4_native_menu.png"; $ws.SendKeys('{ESC}'); Start-Sleep 1; $ws.SendKeys('{ESC}'); Start-Sleep 1
Rec-Stop
Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force
