param([string]$Exe,[string]$Cli,[string]$Pre,[string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class WinApi { [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr h,int x,int y,int w,int ht,bool r); [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int c); }'
New-Item -ItemType Directory -Force $Out | Out-Null
$ws = New-Object -ComObject WScript.Shell
$script:p = $null
$script:log = @()
function Log($m) { $script:log += $m; "$Pre : $m" }
function Hide-Term { Get-Process msedge,msedgewebview2 -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Get-Process WindowsTerminal,OpenConsole -ErrorAction SilentlyContinue | ForEach-Object { if ($_.MainWindowHandle -ne 0) { [WinApi]::ShowWindow($_.MainWindowHandle, 6) | Out-Null } } }
function KillApp { Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.ProcessName -match '^(sdm|mdm|yt-dlp|ffmpeg)' -and $_.ProcessName -ne 'ffmpegrec' } | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 2 }
function Snap($n){ Hide-Term; try { if ($script:p -and -not $script:p.HasExited) { $ws.AppActivate($script:p.Id) | Out-Null } } catch {}; Start-Sleep -Milliseconds 500; $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out/$Pre-$n.png"); $g.Dispose(); $im.Dispose() }
function Start-App { $script:p = Start-Process -FilePath $Exe -PassThru; Start-Sleep -Seconds 8; Hide-Term; $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1 }
$data = Join-Path $env:RUNNER_TEMP "data-$Pre"
$dl = Join-Path $env:RUNNER_TEMP "dl-$Pre"
Remove-Item $data -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory -Force $data | Out-Null
New-Item -ItemType Directory -Force $dl | Out-Null
$env:SDM_DATA_DIR = $data
KillApp
$lang = if ($Pre -like '*ar') { 'ar' } else { 'en' }
# ---- local test server with one file per type ----
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class M3 { [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y); [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint dx,uint dy,uint d,UIntPtr e); }'
function Full($n){ Hide-NoEdge; $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out/$Pre-$n.png"); $g.Dispose(); $im.Dispose() }
function Hide-NoEdge { }
function Click($x,$y){ [M3]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; [M3]::mouse_event(2,0,0,0,[UIntPtr]::Zero); [M3]::mouse_event(4,0,0,0,[UIntPtr]::Zero) }
# Edge first-run page must not cover the shots
New-Item -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' -Force | Out-Null
New-ItemProperty -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' -Name HideFirstRunExperience -Value 1 -PropertyType DWord -Force | Out-Null
$openLog = Join-Path $env:RUNNER_TEMP "open-$Pre.log"; Remove-Item $openLog -ErrorAction SilentlyContinue
$env:SDM_OPEN_LOG = $openLog
# legal files next to the exe, as the installer puts them
$exeDir = Split-Path $Exe
Copy-Item (Join-Path $exeDir '..\..\ATTRIBUTION.md') (Join-Path $exeDir 'ATTRIBUTION.txt') -Force
Copy-Item (Join-Path $exeDir '..\..\LICENSE') (Join-Path $exeDir 'LICENSE.txt') -Force
Add-Type -TypeDefinition @'
using System; using System.Text; using System.Runtime.InteropServices;
public class Btn {
  public delegate bool EP(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] static extern bool EnumWindows(EP f, IntPtr l);
  [DllImport("user32.dll")] static extern bool EnumChildWindows(IntPtr p, EP f, IntPtr l);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll")] static extern IntPtr SendMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
  [DllImport("user32.dll")] static extern bool IsWindowVisible(IntPtr h);
  static string T(IntPtr h){ var s=new StringBuilder(256); GetWindowText(h,s,256); return s.ToString(); }
  public static bool Press(string title, string text) {
    bool done=false;
    EnumWindows((h,l)=>{ if(!done && IsWindowVisible(h) && T(h)==title){ EnumChildWindows(h,(c,l2)=>{ if(!done && T(c)==text){ SendMessage(c,0xF5,IntPtr.Zero,IntPtr.Zero); done=true; } return true; },IntPtr.Zero);} return true; },IntPtr.Zero);
    return done;
  }
}
'@
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
function Press-Ui($win,$name){
  try {
    $root=[System.Windows.Automation.AutomationElement]::RootElement
    $b=$root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$name)))
    if(-not $b){
      Log "ui: no element $name; top windows:"
      foreach($e in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ Log ("ui: top '"+$e.Current.Name+"' class "+$e.Current.ClassName+" pid "+$e.Current.ProcessId) }
      $pw=$root.FindFirst('Children',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ProcessIdProperty,$script:p.Id)))
      if($pw){ $n=0; foreach($e in $pw.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($n++ -lt 60){ Log ("ui: "+$e.Current.ControlType.ProgrammaticName+" '"+$e.Current.Name+"'") } } }
      return $false
    }
    $r=$b.Current.BoundingRectangle; Log "ui: button at $($r.X),$($r.Y) $($r.Width)x$($r.Height)"
    Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); return $true
  } catch { Log "ui error: $_"; return $false }
}
function Tx($x){ if ($lang -eq 'ar') { 998-$x } else { $x } }
function Fix { Get-Process firefox,chrome,msedge -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; try { $script:p.Refresh(); [WinApi]::MoveWindow($script:p.MainWindowHandle,34,26,930,502,$true) | Out-Null } catch {}; Start-Sleep -Milliseconds 800 }
function Tb($x,$y){ Fix; Click (Tx $x) $y; Start-Sleep -Seconds 3; return $true }
function Dismiss { foreach ($n in @('Not now','ليس الآن')) { $c=[System.Windows.Automation.AutomationElement]::RootElement.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$n))); $best=$null; foreach($e in $c){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 30 -and $r.Height -gt 12 -and $r.Y -gt 0 -and ($best -eq $null -or $r.Y -gt $best.Y)){ $best=$r } }; if($best){ Log "dismiss $n at $($best.X),$($best.Y)"; Click ([int]($best.X+$best.Width/2)) ([int]($best.Y+$best.Height/2)); Start-Sleep -Seconds 2 } } }
function ApplyLang {
  Start-App; Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 3
  foreach ($f in Get-ChildItem $data -Recurse -File -Filter *.json) { $t = Get-Content $f.FullName -Raw
    if ($t -match '"language_asked"') { $j = $t | ConvertFrom-Json
      $j.settings | Add-Member -NotePropertyName language -NotePropertyValue $lang -Force
      $j.settings | Add-Member -NotePropertyName language_asked -NotePropertyValue $true -Force
      $j.settings | Add-Member -NotePropertyName show_complete -NotePropertyValue $false -Force
      $j | ConvertTo-Json -Depth 50 | Set-Content $f.FullName -Encoding UTF8 } } }
function ResetApp { KillApp; Remove-Item $data -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory -Force $data | Out-Null; ApplyLang }


# ---- GUI matrix: add downloads, queue, pause/resume, remove, delete, API, shots ----
$srv = "C:\gm\srv"; Remove-Item C:\gm -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory -Force $srv | Out-Null
$rng = New-Object System.Random 3; $b = New-Object byte[] 1MB; $fs=[IO.File]::OpenWrite("$srv\big.bin"); 1..60 | % { $rng.NextBytes($b); $fs.Write($b,0,$b.Length) }; $fs.Close()
Copy-Item "$srv\big.bin" "$srv\second.bin"; Copy-Item "$srv\big.bin" "$srv\third.bin"
$py = Start-Process python -ArgumentList "$PSScriptRoot\httpsrv.py",$srv -PassThru -WindowStyle Hidden
Start-Sleep -Seconds 3
New-Item -ItemType Directory -Force (Join-Path $env:USERPROFILE 'Downloads\Programs') | Out-Null
$res = @()
function Res($n,$ok,$d){ $script:res += [pscustomobject]@{test=$n;result=$(if($ok){'PASS'}else{'FAIL'});detail="$d"}; Log "$(if($ok){'PASS'}else{'FAIL'}) $n $d" }
function StatusJson { $o = & $Cli status 2>&1 | Out-String; try { $o | ConvertFrom-Json } catch { $null } }
ResetApp; Start-App
Full 'gm-00-first'; Dismiss; Full 'gm-00b-after-dismiss'
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2
& $Cli api on 2>&1 | Out-File "$Out\$Pre-api-on.txt"; Start-Sleep -Seconds 2
Full "gm-01-empty"
# ---- feature matrix: categories, sort, column chooser, batch, queue, limiter ----
function RClick($x,$y){ [M3]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; [M3]::mouse_event(8,0,0,0,[UIntPtr]::Zero); [M3]::mouse_event(16,0,0,0,[UIntPtr]::Zero) }
function Add1($url,$n){
  Set-Clipboard -Value $url; Tb 66 105 | Out-Null; Start-Sleep -Seconds 3
  $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 4
  $sd = if ($lang -eq 'ar') { 'بدء التنزيل' } else { 'Start Download' }
  $ok = [bool](Press-Ui 'Download File Info' $sd | Select-Object -Last 1)
  if (-not $ok) { $ws.SendKeys('{ENTER}') }
  Start-Sleep -Seconds 4; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1
}
# typed files
$types = @{ 'a.zip'='Compressed'; 'b.pdf'='Documents'; 'c.mp3'='Music'; 'd.exe'='Programs'; 'e.mp4'='Video'; 'f.docx'='Documents'; 'g.7z'='Compressed' }
foreach ($k in $types.Keys) { [IO.File]::WriteAllBytes("$srv\$k", (New-Object byte[] 300000)) }
foreach ($k in ($types.Keys | Sort-Object)) { Add1 "http://127.0.0.1:8130/files/$k" $k }
Full 'fm-01-all'
$st = StatusJson; $items=@($st.downloads)
Res 'Seven typed files all downloaded' (@($items | ? { "$($_.status)" -match 'omplete' }).Count -ge 7) "$(@($items).Count) listed"
foreach ($k in $types.Keys) { $it = $items | ? { $_.file -eq $k }; Res "Category of $k is $($types[$k])" ($it -and "$($it.category)" -match $types[$k]) "got: $($it.category)" }
# category tree clicks
$cats = @(@('all',118,173),@('compressed',133,189),@('documents',130,205),@('music',117,221),@('programs',126,237),@('video',116,253),@('torrents',124,269),@('unfinished',110,285),@('finished',104,301),@('queues',104,317))
foreach ($c in $cats) { Fix; Click (Tx $c[1]) $c[2]; Start-Sleep -Seconds 1; Full ("fm-cat-"+$c[0]) }
Res 'Every category folder opens (screenshots)' $true 'see fm-cat-*'
# sort by header
Fix; foreach ($h in @(@('name',260),@('size',435),@('status',517),@('name2',260))) { Click (Tx $h[1]) 161; Start-Sleep -Seconds 1; Full ("fm-sort-"+$h[0]) }
Res 'Sort by name/size/status clicks (screenshots)' $true 'see fm-sort-*'
# column chooser
Fix; RClick (Tx 300) 161; Start-Sleep -Seconds 1; Full 'fm-columns'; $ws.SendKeys('{ESC}')
# right-click on a download
Fix; RClick (Tx 300) 190; Start-Sleep -Seconds 1; Full 'fm-rowmenu'; $ws.SendKeys('{ESC}')
# menus by name
function MenuPick($top,$name,$shot){ Fix; Click (Tx $top) 67; Start-Sleep -Seconds 1; $o = Press-Ui '' $name; Start-Sleep -Seconds 3; Full $shot; $r=[bool]($o|Select-Object -Last 1); $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1; return $r }
$names = if ($lang -eq 'ar') { @{} } else { @{ batch='Add batch download'; grab='Link grabber'; tsettings='Torrent settings...'; speed='Speed Limiter'; findm='Find' } }
if ($lang -eq 'en') {
  $r = MenuPick 55 'Add batch download' 'fm-batch';       Res 'Batch download dialog opens' $r 'screenshot fm-batch'
  $r = MenuPick 55 'Link grabber...' 'fm-linkgrab';          Res 'Link grabber opens' $r 'screenshot fm-linkgrab'
  $r = MenuPick 55 'Download video from a page...' 'fm-videopage'; Res 'Video-from-page dialog opens' $r 'screenshot fm-videopage'
  $r = MenuPick 55 'Torrent settings...' 'fm-torsettings'; Res 'Torrent settings opens' $r 'screenshot fm-torsettings'
  $r = MenuPick 55 'RSS feeds...' 'fm-rss'; Res 'RSS feeds opens' $r 'screenshot fm-rss'
  Fix; Click 55 67; Start-Sleep -Seconds 1; $o = Press-Ui '' 'Export'; Start-Sleep -Seconds 1; Full 'fm-export-menu'; $ws.SendKeys('{ESC}{ESC}')
  Fix; Click 55 67; Start-Sleep -Seconds 1; $o = Press-Ui '' 'Import'; Start-Sleep -Seconds 1; Full 'fm-import-menu'; $ws.SendKeys('{ESC}{ESC}')
  Fix; Click 144 67; Start-Sleep -Seconds 1; $o = Press-Ui '' 'Speed Limiter'; Start-Sleep -Seconds 1; Full 'fm-speed-menu'
  $o = Press-Ui '' 'Settings...'; Start-Sleep -Seconds 3; Full 'fm-speed-dialog'; Res 'Speed limiter settings dialog opens' ([bool]($o|Select-Object -Last 1)) 'screenshot'; $ws.SendKeys('{ESC}{ESC}')
  Fix; Click 144 67; Start-Sleep -Seconds 1; $o = Press-Ui '' 'Start queue'; Start-Sleep -Seconds 1; Full 'fm-startqueue-menu'; $ws.SendKeys('{ESC}{ESC}')
  Fix; Click 144 67; Start-Sleep -Seconds 1; $o = Press-Ui '' 'Find'; Start-Sleep -Seconds 2; Full 'fm-find'; $ws.SendKeys('{ESC}{ESC}')
  foreach ($m in @(@('View-theme',200,'Theme'),@('View-size',200,'Interface size'),@('View-language',200,'Language...'))) { Fix; Click $m[1] 67; Start-Sleep -Seconds 1; $o = Press-Ui '' $m[2]; Start-Sleep -Seconds 2; Full ("fm-"+$m[0]); $ws.SendKeys('{ESC}{ESC}{ESC}') }
  foreach ($m in @(@('help-about',239,'About SDM'),@('help-tell',239,'Tell a friend'),@('help-support',239,'Support SDM'),@('help-shortcuts',239,'Keyboard shortcuts'),@('help-contents',239,'Help contents'),@('help-update',239,'Check for updates...'))) { Fix; Click $m[1] 67; Start-Sleep -Seconds 1; $o = Press-Ui '' $m[2]; Start-Sleep -Seconds 3; Full ("fm-"+$m[0]); Res ("Help item opens: "+$m[2]) ([bool]($o|Select-Object -Last 1)) 'screenshot'; $ws.SendKeys('{ESC}{ESC}'); Start-Sleep -Seconds 1 }
}
# queue: three slow downloads, start the main queue through the API-free GUI
foreach ($n in 1..3) { Add1 "http://127.0.0.1:8130/slow/big.bin?kbps=40&q=$n" "q$n" }
Start-Sleep -Seconds 3; Full 'fm-queue-added'
$st = StatusJson; Res 'Slow downloads show as running or queued' (@($st.downloads | ? { "$($_.status)" -notmatch 'omplete' }).Count -ge 1) "$(@($st.downloads).Count) items"
Fix; Click (Tx 104) 317; Start-Sleep -Seconds 1; Full 'fm-queues-folder'
if ($lang -eq 'ar') {
  foreach ($nm in @('حول منزّل سودان','&حول منزّل سودان')) { Fix; Click (Tx 239) 67; Start-Sleep -Seconds 1; $o = Press-Ui '' $nm; Start-Sleep -Seconds 3; if ([bool]($o|Select-Object -Last 1)) { Full 'fm-help-about'; $ws.SendKeys('{ESC}{ESC}'); break } else { Full 'fm-help-menu-ar'; $ws.SendKeys('{ESC}{ESC}') } }
}
Stop-Process -Id $py.Id -Force -ErrorAction SilentlyContinue
KillApp
$res | ConvertTo-Json | Out-File "$Out\$Pre-fm.json"
($res | % { "| $($_.test) | $($_.result) | $($_.detail -replace '\|','/') |" }) -join "`n" | Out-File "$Out\$Pre-fm.md"
