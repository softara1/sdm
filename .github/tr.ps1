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
# UIA calls fail with "Unrecognized error" when a window or menu vanishes mid-scan (a download
# finishing closes its progress window). Retry a few times, then answer empty.
function UIAFindAll($el,$scope,$cond){ for($i=0;$i -lt 4;$i++){ try { return @($el.FindAll($scope,$cond)) } catch { Start-Sleep -Milliseconds 700 } }; Log "ui: FindAll retried out"; @() }
function UIAFindFirst($el,$scope,$cond){ for($i=0;$i -lt 4;$i++){ try { return $el.FindFirst($scope,$cond) } catch { Start-Sleep -Milliseconds 700 } }; $null }
function Press-Ui($win,$name){
  try {
    $root=[System.Windows.Automation.AutomationElement]::RootElement
    $b=(UIAFindFirst $root 'Descendants' (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$name)))
    if(-not $b){
      Log "ui: no element $name; top windows:"
      foreach($e in (UIAFindAll $root 'Children' ([System.Windows.Automation.Condition]::TrueCondition))){ Log ("ui: top '"+$e.Current.Name+"' class "+$e.Current.ClassName+" pid "+$e.Current.ProcessId) }
      $pw=(UIAFindFirst $root 'Children' (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ProcessIdProperty,$script:p.Id)))
      if($pw){ $n=0; foreach($e in (UIAFindAll $pw 'Descendants' ([System.Windows.Automation.Condition]::TrueCondition))){ if($n++ -lt 60){ Log ("ui: "+$e.Current.ControlType.ProgrammaticName+" '"+$e.Current.Name+"'") } } }
      return $false
    }
    try { $pat=$b.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern); if($pat){ Log "ui: invoking $name"; $pat.Invoke(); Start-Sleep -Milliseconds 500; return $true } } catch {}
    $r=$b.Current.BoundingRectangle; Log "ui: button at $($r.X),$($r.Y) $($r.Width)x$($r.Height)"
    Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); return $true
  } catch { Log "ui error: $_"; return $false }
}
function Tx($x){ if ($lang -eq 'ar') { 998-$x } else { $x } }
function Fix { Get-Process firefox,chrome,msedge -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; try { $script:p.Refresh(); [WinApi]::MoveWindow($script:p.MainWindowHandle,34,26,930,502,$true) | Out-Null } catch {}; Start-Sleep -Milliseconds 800 }
function Tb($x,$y){ Fix; Click (Tx $x) $y; Start-Sleep -Seconds 3; return $true }
function Dismiss { foreach ($n in @('Not now','ليس الآن')) { $c=(UIAFindAll ([System.Windows.Automation.AutomationElement]::RootElement) 'Descendants' (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$n))); $best=$null; foreach($e in $c){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 30 -and $r.Height -gt 12 -and $r.Y -gt 0 -and ($best -eq $null -or $r.Y -gt $best.Y)){ $best=$r } }; if($best){ Log "dismiss $n at $($best.X),$($best.Y)"; Click ([int]($best.X+$best.Width/2)) ([int]($best.Y+$best.Height/2)); Start-Sleep -Seconds 2 } } }
function ApplyLang {
  Start-App; Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 3
  foreach ($f in Get-ChildItem $data -Recurse -File -Filter *.json) { $t = Get-Content $f.FullName -Raw
    if ($t -match '"language_asked"') { $j = $t | ConvertFrom-Json
      $j.settings | Add-Member -NotePropertyName language -NotePropertyValue $lang -Force
      $j.settings | Add-Member -NotePropertyName language_asked -NotePropertyValue $true -Force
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
# ---- tray: hide to the notification area, list menu, restore one, restore all ----
Add-Type -TypeDefinition @'
using System; using System.Text; using System.Collections.Generic; using System.Runtime.InteropServices;
public class PW {
  public delegate bool EP(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] static extern bool EnumWindows(EP f, IntPtr l);
  [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll")] static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out R r);
  [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr h,int x,int y,int w,int ht,bool r);
  public struct R { public int Left, Top, Right, Bottom; }
  public static List<string> Find(uint pid) {
    var list = new List<string>();
    EnumWindows((h,l)=>{ uint p; GetWindowThreadProcessId(h, out p); if(p==pid && IsWindowVisible(h)){ var s=new StringBuilder(256); GetWindowText(h,s,256); if(s.ToString().Contains("%")){ R r; GetWindowRect(h,out r); list.Add(h.ToString()+","+r.Left+","+r.Top+","+r.Right+","+r.Bottom); } } return true; }, IntPtr.Zero);
    return list;
  }
}
'@
function ProgRects { $o=@(); foreach($s in [PW]::Find($script:p.Id)){ $a=$s.Split(','); $o += [pscustomobject]@{h=[long]$a[0];x=[int]$a[1];y=[int]$a[2];r=[int]$a[3];b=[int]$a[4]} }; $o }
function DumpP($t){ ProgRects | % { Log ("$t prog at "+$_.x+","+$_.y+" .. "+$_.r+","+$_.b) } }
function Cascade { $i=0; foreach($w in @(ProgRects)){ [PW]::MoveWindow($w.h, (40+$i*130), (40+$i*70), ($w.r-$w.x), ($w.b-$w.y), $true) | Out-Null; $i++ }; Start-Sleep -Milliseconds 800 }
function Close-Dlg($title,$btn){ $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($w in (UIAFindAll $root 'Children' ([System.Windows.Automation.Condition]::TrueCondition))){ if($w.Current.Name -eq $title){ $b=(UIAFindFirst $w 'Descendants' (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$btn))); if($b){ $r=$b.Current.BoundingRectangle; Log "closing '$title' via $btn"; Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); Start-Sleep -Seconds 2; return $true } } }; $false }
function Wins { $root=[System.Windows.Automation.AutomationElement]::RootElement; $o=@(); foreach($e in (UIAFindAll $root 'Children' ([System.Windows.Automation.Condition]::TrueCondition))){ if($e.Current.ProcessId -eq $script:p.Id){ $r=$e.Current.BoundingRectangle; $o += [pscustomobject]@{name=$e.Current.Name;x=$r.X;y=$r.Y;w=$r.Width;h=$r.Height;off=$e.Current.IsOffscreen} } }; $o }
function ProgWins { Wins | ? { $_.name -notmatch '^Sudan Download Manager|^منزّل' -and $_.w -gt 250 -and -not $_.off } }
function Dump($t){ Wins | % { Log ("$t win '"+$_.name+"' "+[int]$_.x+","+[int]$_.y+" "+[int]$_.w+"x"+[int]$_.h+" off="+$_.off) } }
function FindTray {
  $root=[System.Windows.Automation.AutomationElement]::RootElement
  foreach($e in (UIAFindAll $root 'Descendants' ([System.Windows.Automation.Condition]::TrueCondition))){
    if($e.Current.ControlType.ProgrammaticName -match 'Button'){
      $r=$e.Current.BoundingRectangle
      if($r.Y -gt 600 -and $e.Current.Name -match 'Sudan|SDM|منزّل' -and $e.Current.Name -notmatch 'running windows'){ Log "tray icon candidate: '$($e.Current.Name)' at $([int]$r.X),$([int]$r.Y)"; return $e }
    }
  }
  $null }
function TrayDump {
  $root=[System.Windows.Automation.AutomationElement]::RootElement
  $n=0; foreach($e in (UIAFindAll $root 'Descendants' ([System.Windows.Automation.Condition]::TrueCondition))){
    if($e.Current.ControlType.ProgrammaticName -match 'Button'){ $r=$e.Current.BoundingRectangle
      if($r.Y -gt 600 -and $n++ -lt 60){ Log ("traydump '"+$e.Current.Name+"' class "+$e.Current.ClassName+" "+[int]$r.X+","+[int]$r.Y+" "+[int]$r.Width+"x"+[int]$r.Height) } } } }
function OpenTrayMenu($shot){
  $b = FindTray
  if (-not $b) { # open the hidden-icons chevron
    $root=[System.Windows.Automation.AutomationElement]::RootElement
    $ch=(UIAFindFirst $root 'Descendants' (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,'Show Hidden Icons')))
    if($ch){ $r=$ch.Current.BoundingRectangle; Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); Start-Sleep -Seconds 2; $b = FindTray }
  }
  if ($b) { $r=$b.Current.BoundingRectangle; Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); Start-Sleep -Seconds 2; Full $shot; MenuDump; return $true }
  Full "$shot-notfound"; TrayDump; return $false
}
function MenuDump { $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($w in (UIAFindAll $root 'Children' ([System.Windows.Automation.Condition]::TrueCondition))){ if($w.Current.ClassName -match '#32768|Popup|Menu'){ Log ("menu popup: '"+$w.Current.Name+"' class "+$w.Current.ClassName); foreach($e in (UIAFindAll $w 'Descendants' ([System.Windows.Automation.Condition]::TrueCondition))){ Log ("  popup item "+$e.Current.ControlType.ProgrammaticName+" '"+$e.Current.Name+"'") } } } }
function PressMenu($pattern){ $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($e in (UIAFindAll $root 'Descendants' ([System.Windows.Automation.Condition]::TrueCondition))){ if($e.Current.ControlType.ProgrammaticName -match 'MenuItem' -and $e.Current.Name -match $pattern){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 0){ Log "menu item '$($e.Current.Name)'"; Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); return $true } } }; $false }
function ListMenu { $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($e in (UIAFindAll $root 'Descendants' ([System.Windows.Automation.Condition]::TrueCondition))){ if($e.Current.ControlType.ProgrammaticName -match 'MenuItem'){ Log ("menu entry: '"+$e.Current.Name+"'") } } }
Dismiss
# three downloads, each with its progress window; windows are cascaded aside so the toolbar stays clickable
foreach ($n in 1..3) {
  Cascade
  Set-Clipboard -Value "http://127.0.0.1:8130/vslow/file$n.bin"; Fix; Click (Tx 66) 105; Start-Sleep -Seconds 3; $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 4
  $null = Press-Ui 'Download File Info' 'Start Download'; Start-Sleep -Seconds 4
  $null = Close-Dlg 'Duplicate download link' 'Cancel'
  $null = Close-Dlg 'Download File Info' 'Cancel'
  DumpP "add$n"
}
Cascade
Full 'tr-01-three-progress-windows'; Dump 'A'; DumpP 'A'
$pw = @(ProgRects); Res 'Progress windows are open for the downloads' ($pw.Count -ge 3) "$($pw.Count) window(s)"
# the arrow button (hide to the notification area): leftmost of the four caption buttons
foreach ($w in $pw) { $mx=[int]($w.r - 163); $my=[int]($w.y+15); Click $mx $my; Start-Sleep -Seconds 2 }
Full 'tr-02-after-hide'; Dump 'B'; DumpP 'B'
$left = @(ProgRects); Res 'Arrow button hides the progress windows' ($left.Count -lt $pw.Count) "before $($pw.Count) after $($left.Count)"
$ok = OpenTrayMenu 'tr-03-tray-menu'; Res 'Tray icon is findable (visible in the notification area or overflow)' $ok ''
ListMenu
Full 'tr-03b-tray-menu'
$r1 = PressMenu '^[0-9]+%'; Start-Sleep -Seconds 3; Full 'tr-04-restore-one'; Dump 'C'
Res 'Clicking a download entry restores its window' ($r1 -and @(ProgWins).Count -ge 1) "windows now: $(@(ProgWins).Count)"
# hide again, then Restore all
foreach ($w in @(ProgWins)) { $mx=[int]($w.x + $w.w - 46*4 + 23); $my=[int]($w.y+15); Click $mx $my; Start-Sleep -Seconds 2 }
Full 'tr-05-hidden-again'
$ok2 = OpenTrayMenu 'tr-06-tray-menu-2'
$r2 = PressMenu 'Restore all|استعادة كل'; Start-Sleep -Seconds 3; Full 'tr-07-restore-all'; Dump 'D'
Res 'Restore all download windows brings every window back' ($r2 -and @(ProgWins).Count -ge $pw.Count) "windows now: $(@(ProgWins).Count) of $($pw.Count)"
$reg = Get-ChildItem 'HKCU:\Control Panel\NotifyIconSettings' -ErrorAction SilentlyContinue | % { $p=Get-ItemProperty $_.PSPath; "$($p.ExecutablePath) promoted=$($p.IsPromoted)" } | ? { $_ -match 'sdm' }
Log "notify settings: $reg"; Res 'Tray icon was promoted to the visible area (Windows 11 NotifyIconSettings)' ([bool]($reg -match 'promoted=1')) "$reg"
Stop-Process -Id $py.Id -Force -ErrorAction SilentlyContinue
KillApp
$res | ConvertTo-Json | Out-File "$Out\$Pre-tr.json"
($res | % { "| $($_.test) | $($_.result) | $($_.detail -replace '\|','/') |" }) -join "`n" | Out-File "$Out\$Pre-tr.md"
$script:log | Out-File "$Out\$Pre-tr-log.txt"
