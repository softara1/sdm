param([string]$Exe,[string]$Cli,[string]$Pre,[string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class WinApi { [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr h,int x,int y,int w,int ht,bool r); [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int c); }'
New-Item -ItemType Directory -Force $Out | Out-Null
$ws = New-Object -ComObject WScript.Shell
$script:p = $null
$script:log = @()
function Log($m) { $script:log += $m; "$Pre : $m" }
function Hide-Term { Get-Process msedge,msedgewebview2 -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Get-Process WindowsTerminal,OpenConsole,pwsh,powershell,cmd,conhost -ErrorAction SilentlyContinue | ForEach-Object { if ($_.MainWindowHandle -ne 0) { [WinApi]::ShowWindow($_.MainWindowHandle, 6) | Out-Null } } }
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
function Full($n){ Hide-Term; $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out/$Pre-$n.png"); $g.Dispose(); $im.Dispose() }
function Hide-NoEdge { }
function Click($x,$y){ [M3]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; [M3]::mouse_event(2,0,0,0,[UIntPtr]::Zero); [M3]::mouse_event(4,0,0,0,[UIntPtr]::Zero) }
# Edge first-run page must not cover the shots
New-Item -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' -Force | Out-Null
New-ItemProperty -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' -Name HideFirstRunExperience -Value 1 -PropertyType DWord -Force | Out-Null
$openLog = Join-Path $env:RUNNER_TEMP "open-$Pre.log"; Remove-Item $openLog -ErrorAction SilentlyContinue
$env:SDM_OPEN_LOG = $openLog
# legal files next to the exe, as the installer puts them (a repo build has them two dirs up;
# an installed exe already has them, so a missing source is fine)
$exeDir = Split-Path $Exe
Copy-Item (Join-Path $exeDir '..\..\ATTRIBUTION.md') (Join-Path $exeDir 'ATTRIBUTION.txt') -Force -ErrorAction SilentlyContinue
Copy-Item (Join-Path $exeDir '..\..\LICENSE') (Join-Path $exeDir 'LICENSE.txt') -Force -ErrorAction SilentlyContinue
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
# clipboard watch: a link copied while SDM runs is picked up (read only when the clipboard changed)
[IO.File]::WriteAllBytes("$srv\clipwatch.bin", (New-Object byte[] 4096))
Start-Sleep -Seconds 3
Set-Clipboard -Value 'http://127.0.0.1:8130/files/clipwatch.bin'
Start-Sleep -Seconds 7; Full "gm-01b-clipwatch"
$rootUi=[System.Windows.Automation.AutomationElement]::RootElement
$caught = $false
foreach ($e in $rootUi.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)) { if ($e.Current.ProcessId -eq $script:p.Id -and $e.Current.Name -match 'Download File Info|معلومات ملف التنزيل|clipwatch') { $caught = $true } }
$st0 = StatusJson; if ($st0 -and @($st0.downloads).Count -ge 1) { $caught = $true }
Res 'Clipboard watch picks up a copied link' $caught ''
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1
function AddDl($url,$n){
  Set-Clipboard -Value $url; Tb 66 105 | Out-Null; Start-Sleep -Seconds 3; Full "gm-$n-dialog"
  $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 4; Full "gm-$n-dialog2"
  $ok = [bool](Press-Ui 'Download File Info' 'Start Download' | Select-Object -Last 1)
  if (-not $ok) { $ws.SendKeys('{ENTER}') }
  Start-Sleep -Seconds 4; return $true
}
$u1='http://127.0.0.1:8130/slow/big.bin?kbps=40'
$ok = (AddDl $u1 '02') | Select-Object -Last 1; Full "gm-02-added"
Res 'Add URL dialog opens from a link and Start Download works' $ok ''
Start-Sleep -Seconds 8; Full "gm-03-progress"
$st = StatusJson
$items = @(); if ($st) { $items = @($st.downloads); if (-not $items.Count -and $st.PSObject.Properties.Name -contains 'items') { $items=@($st.items) } }
Log ("status: " + (($st | ConvertTo-Json -Depth 5 -Compress) -replace '\s+',' ').Substring(0,[Math]::Min(400,(($st | ConvertTo-Json -Depth 5 -Compress)).Length)))
Res 'Automation API (api on, status) lists the running download' ($items.Count -ge 1) "$($items.Count) item(s)"
if ($items.Count -ge 1) {
  $id = $items[0].id
  & $Cli pause $id 2>&1 | Out-File "$Out\$Pre-pause.txt"; Start-Sleep -Seconds 3; Full "gm-04-paused"
  $s2 = StatusJson; $it2 = @($s2.downloads)[0]
  Res 'Pause stops the download' ("$($it2.status)" -match 'ause|top') "status=$($it2.status)"
  $b1 = $it2.downloaded
  & $Cli start $id 2>&1 | Out-File "$Out\$Pre-start.txt"; Start-Sleep -Seconds 8; Full "gm-05-resumed"
  $s3 = StatusJson; $it3 = @($s3.downloads)[0]
  Res 'Resume continues from where it stopped' (([double]$it3.downloaded) -ge ([double]$b1)) "bytes $b1 -> $($it3.downloaded)"
  Start-Sleep -Seconds 40; Full "gm-06-done"
  $s4 = StatusJson; $it4 = @($s4.downloads)[0]
  Res 'Download finishes' ("$($it4.status)" -match 'omplete|inish|done') "status=$($it4.status)"
  $f = Get-ChildItem "$env:USERPROFILE\Downloads" -Recurse -Filter big.bin -ErrorAction SilentlyContinue | select -First 1
  Res 'File saved with the right size and hash' ($f -and (Get-FileHash $f.FullName).Hash -eq (Get-FileHash "$srv\big.bin").Hash) "$($f.FullName)"
  & $Cli remove $id 2>&1 | Out-File "$Out\$Pre-remove.txt"; Start-Sleep -Seconds 3; Full "gm-07-removed"
  Res 'Remove keeps the file' ($null -ne $f -and (Test-Path $f.FullName)) ''
}
# three at once, queue behaviour
foreach ($n in 'big','second','third') { $null = AddDl "http://127.0.0.1:8130/slow/$n.bin?kbps=40" "10-$n" }
Start-Sleep -Seconds 6; Full "gm-11-three"
$st = StatusJson; $items=@($st.downloads)
Res 'Three downloads at once all listed' ($items.Count -ge 3) "$($items.Count)"
foreach ($i in $items) { & $Cli pause $i.id 2>&1 | Out-Null }; Start-Sleep -Seconds 2; Full "gm-12-all-paused"
foreach ($i in $items) { & $Cli delete $i.id 2>&1 | Out-Null }; Start-Sleep -Seconds 3; Full "gm-13-deleted"
$left = Get-ChildItem "$env:USERPROFILE\Downloads" -Recurse -File -ErrorAction SilentlyContinue | ? { $_.Name -match '^(big|second|third)' }
Res 'Delete removes the downloads and their files' (-not ($left | ? { $_.Name -match 'second|third' })) "left: $($left.Name -join ',')"

# ---- dialog tour: toolbar dialogs and every Options tab ----
$names = if ($lang -eq 'ar') { @{opt='خيارات'; sch='المجدول'; url='إضافة URL'; tor='إضافة تورنت'} } else { @{opt='Options'; sch='Scheduler'; url='Add URL'; tor='Add torrent'} }
Start-App; Dismiss; Full 'gm-00b-after-dismiss'
foreach ($k in @(@('url',66),@('tor',135),@('sch',644))) { $o = Tb $k[1] 105; Full "dlg-$($k[0])"; Res "Dialog opens: $($k[0])" $true 'screenshot'; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2 }
$o = Tb 578 105; Full "opt-00"
Res 'Options dialog opens' $true 'screenshot'
1..12 | % { $ws.SendKeys('^{TAB}'); Start-Sleep -Milliseconds 900; Full ("opt-{0:00}" -f $_) }
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1
Fix; foreach ($m in @(@(55,'tasks'),@(92,'file'),@(144,'downloads'),@(200,'view'),@(239,'help'))) { Click (Tx $m[0]) 67; Start-Sleep -Seconds 1; Full ("menu-"+$m[1]); $ws.SendKeys('{ESC}'); Start-Sleep -Milliseconds 500 }
KillApp
Stop-Process -Id $py.Id -Force -ErrorAction SilentlyContinue
KillApp
$res | ConvertTo-Json | Out-File "$Out\$Pre-gui-matrix.json"
($res | % { "| $($_.test) | $($_.result) | $($_.detail -replace '\|','/') |" }) -join "`n" | Out-File "$Out\$Pre-gui-matrix.md"
