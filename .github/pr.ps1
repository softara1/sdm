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
# ---- progress window: minimize and restore ----
function TopWin($pattern){ $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($e in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.Name -match $pattern -and $e.Current.ProcessId -eq $script:p.Id){ return $e } }; $null }
function Listing($tag){ $root=[System.Windows.Automation.AutomationElement]::RootElement; foreach($e in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ $r=$e.Current.BoundingRectangle; Log ("$tag top '"+$e.Current.Name+"' pid "+$e.Current.ProcessId+" rect "+[int]$r.X+","+[int]$r.Y+" "+[int]$r.Width+"x"+[int]$r.Height+" off="+$e.Current.IsOffscreen) } }
Set-Clipboard -Value 'http://127.0.0.1:8130/slow/big.bin'
Fix; Click (Tx 66) 105; Start-Sleep -Seconds 3; $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 4
$null = Press-Ui 'Download File Info' 'Start Download'; Start-Sleep -Seconds 4
Full 'pr-01-progress-window'; Listing 'A'
$w = TopWin 'Download|%|big'
Res 'A progress window is open' ([bool]$w) ($(if($w){$w.Current.Name}else{'none'}))
if ($w) {
  $r = $w.Current.BoundingRectangle; Log "progress rect $($r.X),$($r.Y) $($r.Width)x$($r.Height)"
  # Minimize button: second from the right in the drawn title bar (46 px each at 100%)
  $mx = [int]($r.X + $r.Width - 46*3 + 23); $my = [int]($r.Y + 15)
  Click $mx $my; Start-Sleep -Seconds 3; Full 'pr-02-after-minimize'; Listing 'B'
  $w2 = TopWin 'Download|%|big'
  Res 'Minimize button minimizes the progress window' ($w2 -and $w2.Current.IsOffscreen -or -not $w2) ''
  # taskbar entries
  $tb=[System.Windows.Automation.AutomationElement]::RootElement.FindFirst('Children',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ClassNameProperty,'Shell_TrayWnd')))
  $btns=@(); if($tb){ foreach($e in $tb.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.ControlType.ProgrammaticName -match 'Button'){ $btns += $e; Log ("taskbar button '"+$e.Current.Name+"'") } } }
  $tbtn = $btns | ? { $_.Current.Name -match 'Sudan|SDM|Download|big|منزّل' } | Select-Object -First 1
  Res 'A taskbar entry exists for the minimized window' ([bool]$tbtn) ($(if($tbtn){$tbtn.Current.Name}else{'none'}))
  if ($tbtn) { $tr=$tbtn.Current.BoundingRectangle; Click ([int]($tr.X+$tr.Width/2)) ([int]($tr.Y+$tr.Height/2)); Start-Sleep -Seconds 2; Full 'pr-03-taskbar-click'
    $tr2 = $tbtn.Current.BoundingRectangle; Listing 'C' }
  $w3 = TopWin 'Download|%|big'
  Res 'Window is back after the taskbar click' ([bool]$w3 -and -not $w3.Current.IsOffscreen) ''
}
# Esc hides the window (download continues): the row's double-click must bring it back
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; Full 'pr-04-after-esc'; Listing 'D'
$w4 = TopWin 'Download|%|big'; Log "after esc present=$([bool]$w4)"
Fix; Click (Tx 300) 190; Start-Sleep -Milliseconds 300; Click (Tx 300) 190; Start-Sleep -Seconds 3; Full 'pr-05-after-rowdouble'; Listing 'E'
$w5 = TopWin 'Download|%|big'
Res 'Double-click on the row brings the progress window back' ([bool]$w5 -and -not $w5.Current.IsOffscreen) ''
Stop-Process -Id $py.Id -Force -ErrorAction SilentlyContinue
KillApp
$res | ConvertTo-Json | Out-File "$Out\$Pre-pr.json"
($res | % { "| $($_.test) | $($_.result) | $($_.detail -replace '\|','/') |" }) -join "`n" | Out-File "$Out\$Pre-pr.md"
$script:log | Out-File "$Out\$Pre-pr-log.txt"
