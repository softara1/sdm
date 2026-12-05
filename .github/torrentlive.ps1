param([string]$Exe,[string]$Cli,[string]$Pre,[string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class WinApi { [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int c); }'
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
if ($lang -eq 'ar') {
  Start-App; Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 3
  foreach ($f in Get-ChildItem $data -Recurse -File -Filter *.json) { $t = Get-Content $f.FullName -Raw
    if ($t -match '"language_asked"') { $j = $t | ConvertFrom-Json
      $j.settings | Add-Member -NotePropertyName language -NotePropertyValue 'ar' -Force
      $j.settings | Add-Member -NotePropertyName language_asked -NotePropertyValue $true -Force
      $j | ConvertTo-Json -Depth 50 | Set-Content $f.FullName -Encoding UTF8 } }
}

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
function ResetApp { KillApp; Remove-Item $data -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory -Force $data | Out-Null }

$tests = @(
  @{ n='debian'; src='https://cdimage.debian.org/debian-cd/current/amd64/bt-cd/debian-13.8.0-amd64-netinst.iso.torrent' },
  @{ n='softara-torrent'; src='https://archive.org/download/softara-essentials-exe-v31-20261203/softara-essentials-exe-v31-20261203_archive.torrent' },
  @{ n='softara-magnet'; src='magnet:?xt=urn:btih:8521b6c6acbf143f3d7ff49e3b10f939b26c5a42&dn=softara-essentials-exe-v31-20261203&tr=http%3A%2F%2Fbt1.archive.org%3A6969%2Fannounce&tr=http%3A%2F%2Fbt2.archive.org%3A6969%2Fannounce&ws=https%3A%2F%2Farchive.org%2Fdownload%2F' }
)
New-Item -ItemType Directory -Force C:\tdl | Out-Null
foreach ($t in $tests) {
  ResetApp
  $n = $t.n; $src = $t.src
  New-Item -ItemType Directory -Force (Join-Path $env:USERPROFILE 'Downloads\Torrents') | Out-Null
  $secs = if ($n -like 'softara*') { 30 } else { 30 }
  $tdl = "C:\tdl\$n"; New-Item -ItemType Directory -Force $tdl | Out-Null
  "== $n : $src" | Out-File "$Out\$Pre-$n-cli.txt"
  $csrc = $src
  if ($src -like 'http*') { $csrc = "C:\tdl\$n.torrent"; Invoke-WebRequest $src -OutFile $csrc -UseBasicParsing }
  & $Cli torrent-info $csrc 2>&1 | Out-File "$Out\$Pre-$n-cli.txt" -Append
  & $Cli torrent-get $csrc -o $tdl --seconds $secs 2>&1 | Out-File "$Out\$Pre-$n-cli.txt" -Append
  Get-ChildItem $tdl -Recurse -File -ErrorAction SilentlyContinue | Select-Object FullName,Length | Out-File "$Out\$Pre-$n-cli.txt" -Append
  Remove-Item $tdl -Recurse -Force -ErrorAction SilentlyContinue
  KillApp
  Start-App
  $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2
  & $Exe $src; Start-Sleep -Seconds 8; Full "$n-1-add"
  $ok=[Btn]::Press('Add torrent','Download Now'); if(-not $ok){ $ok=Press-Ui 'Add torrent' 'Download Now' }; Log "download-now pressed: $ok"; Start-Sleep -Seconds 20; Full "$n-2"; Start-Sleep -Seconds 30; Full "$n-3"; if ($n -like 'softara*') { Start-Sleep -Seconds 50; Full "$n-4"; Start-Sleep -Seconds 60; Full "$n-5" }
  Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue
  KillApp
}
