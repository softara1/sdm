# Clean review materials for the owner, on the CANDIDATE installer (the exact build under
# review): the window, X hiding it with no taskbar button, the hidden-icons panel with SDM's
# icon, the icon's menu, the restored window, and a GIF of the sequence. Every shot is clean:
# terminals are minimized first, and the frame recorder runs hidden.
#
# The icon is forced into the overflow (IsPromoted=0, explorer restarted) — the owner's case —
# so the panel shot and the restore go through the hidden-icons panel itself.
#
#   close-x-review.ps1 -Setup <SDM-1.0.2-setup.exe> -Shots <folder>
param(
  [Parameter(Mandatory)][string]$Setup,
  [Parameter(Mandatory)][string]$Shots,
  [string]$Work = "$env:TEMP\sdm-close-x-review"
)
$ErrorActionPreference = "Stop"
New-Item -ItemType Directory -Force $Shots | Out-Null
if (Test-Path $Work) { Remove-Item -Recurse -Force $Work }
New-Item -ItemType Directory -Force $Work | Out-Null

function Log([string]$m) { Write-Host ("[{0,6:N1}s] {1}" -f ((Get-Date) - $script:t0).TotalSeconds, $m) }
$script:t0 = Get-Date
$script:bad = @()
function Verdict([bool]$ok, [string]$what) {
  if ($ok) { Log "OK: $what" } else { Log "FAILED: $what"; $script:bad += $what }
}

Add-Type @"
using System; using System.Text; using System.Runtime.InteropServices;
public static class XW {
  public delegate bool P(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] public static extern bool EnumWindows(P f, IntPtr l);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint p);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out RECT r);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern IntPtr FindWindowW(string cls, string title);
  [DllImport("user32.dll")] public static extern bool ShowWindowAsync(IntPtr h, int cmd);
  [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] public static extern void mouse_event(uint f, uint dx, uint dy, uint d, UIntPtr e);
  [DllImport("shell32.dll")] public static extern int Shell_NotifyIconGetRect(ref NIIF id, out RECT r);
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int L, T, R, B; }
  [StructLayout(LayoutKind.Sequential)] public struct NIIF { public int cbSize; public IntPtr hWnd; public uint uID; public Guid guidItem; }
  public static IntPtr Find(uint pid, string prefix, out RECT rect) {
    IntPtr found = IntPtr.Zero; RECT fr = new RECT();
    EnumWindows((h, l) => {
      uint q; GetWindowThreadProcessId(h, out q);
      if (q == pid && IsWindowVisible(h)) {
        var sb = new StringBuilder(512); GetWindowText(h, sb, 512);
        if (sb.ToString().StartsWith(prefix)) { found = h; GetWindowRect(h, out fr); return false; }
      }
      return true;
    }, IntPtr.Zero);
    rect = fr; return found;
  }
  public static bool AnyVisible(uint pid) {
    bool found = false;
    EnumWindows((h, l) => {
      uint q; GetWindowThreadProcessId(h, out q);
      if (q == pid && IsWindowVisible(h)) {
        var sb = new StringBuilder(512); GetWindowText(h, sb, 512);
        if (sb.ToString().Length > 0) { found = true; return false; }
      }
      return true;
    }, IntPtr.Zero);
    return found;
  }
  public static int IconRect(Guid g, out RECT r) {
    NIIF id = new NIIF();
    id.cbSize = Marshal.SizeOf(typeof(NIIF));
    id.hWnd = IntPtr.Zero; id.uID = 0; id.guidItem = g;
    return Shell_NotifyIconGetRect(ref id, out r);
  }
}
"@
Add-Type -AssemblyName System.Windows.Forms,System.Drawing

# tray.rs TRAY_ICON_GUID.
$TrayGuid = [Guid]"3c9f1a7b-5d2e-48b4-9f61-7a2c3d4e5f60"
function Icon-Query {
  $r = New-Object XW+RECT
  $hr = [XW]::IconRect($TrayGuid, [ref]$r)
  return @($hr, $r)
}

# No console output in any shot: every terminal window minimized (the script runs on).
function Minimize-Terminals {
  Get-Process | Where-Object { $_.MainWindowHandle -ne 0 -and $_.ProcessName -match '^(pwsh|powershell|cmd|WindowsTerminal|conhost|OpenConsole)$' } | ForEach-Object {
    [XW]::ShowWindowAsync($_.MainWindowHandle, 6) | Out-Null
  }
  Start-Sleep -Milliseconds 700
}

function Snap([string]$name, [switch]$NoMinimize) {
  # The panel and the menu close if the active window changes: nothing is minimized then.
  if (-not $NoMinimize) { Minimize-Terminals }
  Start-Sleep -Milliseconds 300
  $b = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
  $im = New-Object System.Drawing.Bitmap($b.Width, $b.Height)
  $g = [System.Drawing.Graphics]::FromImage($im)
  $g.CopyFromScreen(0, 0, 0, 0, $im.Size)
  $im.Save((Join-Path $Shots "$name.png")); $g.Dispose(); $im.Dispose()
  Log "shot: $name"
}
function Click([int]$x, [int]$y) {
  [XW]::SetCursorPos($x, $y) | Out-Null
  Start-Sleep -Milliseconds 250
  [XW]::mouse_event(2, 0, 0, 0, [UIntPtr]::Zero)
  [XW]::mouse_event(4, 0, 0, 0, [UIntPtr]::Zero)
  Start-Sleep -Milliseconds 500
}
function Click-Rect($r) { Click ([int](($r.L + $r.R) / 2)) ([int](($r.T + $r.B) / 2)) }

function Menu-Open {
  $h = [XW]::FindWindowW("#32768", $null)
  return ($h -ne [IntPtr]::Zero -and [XW]::IsWindowVisible($h))
}
function Find-SdmTrayIcon {
  Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
  $walker = [System.Windows.Automation.TreeWalker]::ControlViewWalker
  $stack = New-Object System.Collections.Generic.Stack[System.Windows.Automation.AutomationElement]
  $stack.Push([System.Windows.Automation.AutomationElement]::RootElement)
  while ($stack.Count -gt 0) {
    $el = $stack.Pop()
    try { if ($el.Current.Name -and $el.Current.Name.StartsWith("Sudan Download Manager")) { return $el } } catch {}
    $child = $walker.GetFirstChild($el)
    while ($child) { $stack.Push($child); $child = $walker.GetNextSibling($child) }
  }
  return $null
}
function Click-FirstMenuItem {
  $until = (Get-Date).AddSeconds(8)
  while ((Get-Date) -lt $until) {
    $h = [XW]::FindWindowW("#32768", $null)
    if ($h -ne [IntPtr]::Zero -and [XW]::IsWindowVisible($h)) {
      $r = New-Object XW+RECT
      [XW]::GetWindowRect($h, [ref]$r) | Out-Null
      Click ([int]($r.L + 40)) ([int]($r.T + 14))
      Start-Sleep -Seconds 2
      return $true
    }
    Start-Sleep -Milliseconds 500
  }
  Log "the tray menu didn't open"
  return $false
}

function Seed([string]$dir, [hashtable]$extra) {
  New-Item -ItemType Directory -Force $dir | Out-Null
  $s = @{
    language = "en"; language_asked = $true; helpers_asked = $true
    update_check = $false; drop_target = $false
    torrent_dht = $false; torrent_lsd = $false; torrent_upnp = $false; torrent_incoming = $false
  }
  foreach ($k in $extra.Keys) { $s[$k] = $extra[$k] }
  @{ next_id = 1; items = @(); version = 2; settings = $s } |
    ConvertTo-Json -Depth 5 | Set-Content -Encoding utf8 (Join-Path $dir "downloads.json")
}
function Start-Sdm([string]$data) {
  $env:SDM_DATA_DIR = $data
  $psi = New-Object System.Diagnostics.ProcessStartInfo
  $psi.FileName = $script:Exe
  $psi.UseShellExecute = $false
  [System.Diagnostics.Process]::Start($psi)
}
function Wait-Win($proc, [int]$secs) {
  $until = (Get-Date).AddSeconds($secs)
  while ((Get-Date) -lt $until) {
    $r = New-Object XW+RECT
    $h = [XW]::Find($proc.Id, "Sudan Download Manager", [ref]$r)
    if ($h -ne [IntPtr]::Zero) { return @($h, $r) }
    Start-Sleep -Milliseconds 500
  }
  throw "no main window for $($proc.Id)"
}
function Try-WaitWin($proc, [int]$secs) { try { return Wait-Win $proc $secs } catch { return $null } }
function Force-Overflow {
  $exePath = $script:Exe.ToLowerInvariant()
  $base = 'HKCU:\Control Panel\NotifyIconSettings'
  if (Test-Path $base) {
    Get-ChildItem $base | ForEach-Object {
      $p = Get-ItemProperty $_.PSPath
      if ($p.ExecutablePath -and $p.ExecutablePath.ToLowerInvariant() -eq $exePath) {
        Set-ItemProperty $_.PSPath -Name IsPromoted -Value 0
        Log "IsPromoted=0 set on $($_.PSChildName)"
      }
    }
  }
  Stop-Process -Name explorer -Force -ErrorAction SilentlyContinue
  Start-Sleep -Seconds 3
  if (-not (Get-Process explorer -ErrorAction SilentlyContinue)) { Start-Process explorer.exe }
  Start-Sleep -Seconds 5
}

# ---- Install the CANDIDATE silently.
Log "installing the candidate from $Setup"
Start-Process $Setup -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',"/LOG=$Work\install.log" -Wait
$script:Exe = @("$env:LOCALAPPDATA\Programs\SDM\sdm.exe", "C:\Program Files\SDM\sdm.exe") |
  Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $script:Exe) { Get-Content "$Work\install.log" -Tail 20; throw "the candidate didn't install" }
Log "installed at $script:Exe ($((Get-Item $script:Exe).VersionInfo.ProductVersion))"

$data = Join-Path $Work "data"
Seed $data @{ extension_asked = $true }
$p = Start-Sdm $data
$main = Wait-Win $p 30
$r = $main[1]
Snap "r1-window"

# The icon into the overflow, the owner's case (the app's one-minute promotion run first).
Log "waiting out the app's own one-minute promotion run before demoting the icon"
Start-Sleep -Seconds 65
Force-Overflow
$until = (Get-Date).AddSeconds(25)
while ((Icon-Query)[0] -lt 0 -and (Get-Date) -lt $until) { Start-Sleep -Seconds 1 }
Verdict ((Icon-Query)[0] -ge 0) "R0: the icon is in the notification area (the panel for us)"

# The recorded part: X, the hidden window, the panel, the icon's menu, the restore.
$frames = Join-Path $Shots "frames"
$stop = Join-Path $Work "record.stop"
$cap = Start-Process pwsh -WindowStyle Hidden -ArgumentList '-NoProfile','-File',"$PSScriptRoot\capture-frames.ps1",'-Out',$frames,'-StopFile',$stop,'-EveryMs','400' -PassThru

Click ($r.R - 14) ($r.T + 12)
Start-Sleep -Seconds 3
Verdict (-not $p.HasExited) "R1: X keeps SDM running"
Verdict (-not [XW]::AnyVisible($p.Id)) "R2: X hides the window (no minimize-to-taskbar)"
Snap "r2-hidden-no-taskbar-button"

# The hidden-icons panel: its chevron sits at the icon's shell rect when the icon is in it.
$q = Icon-Query
Click-Rect $q[1]
Start-Sleep -Seconds 2
Snap "r3-hidden-icons-panel" -NoMinimize

$icon = Find-SdmTrayIcon
Verdict ($null -ne $icon) "R3: SDM's icon shows in the hidden-icons panel"
if ($icon) {
  $b = $icon.Current.BoundingRectangle
  Click ([int]($b.X + $b.Width / 2)) ([int]($b.Y + $b.Height / 2))
  Start-Sleep -Seconds 2
  Verdict (Menu-Open) "R4: the icon's menu opens from the panel"
  Snap "r4-icon-menu" -NoMinimize
  Click-FirstMenuItem | Out-Null
}
$back = Try-WaitWin $p 25
Verdict ($null -ne $back) "R5: the window is back (Open SDM from the panel's icon)"
Snap "r5-restored"

New-Item -ItemType File -Force $stop | Out-Null
$cap.WaitForExit(30000) | Out-Null
if (-not $cap.HasExited) { $cap.Kill() }

# The GIF of the recorded sequence.
if (Test-Path "$frames\f-000001.png") {
  $gif = Join-Path $Shots "review.gif"
  ffmpeg -y -framerate 3 -i "$frames\f-%06d.png" -vf "scale=800:-1:flags=lanczos,split[s0][s1];[s0]palettegen=max_colors=128[p];[s1][p]paletteuse" $gif 2>&1 | Select-Object -Last 2
  if (Test-Path $gif) { Log "gif: $gif ($([math]::Round((Get-Item $gif).Length / 1MB, 1)) MB)" }
  Remove-Item -Recurse -Force $frames
}

$p2 = New-Object System.Diagnostics.ProcessStartInfo
$p2.FileName = $script:Exe; $p2.Arguments = "/exit"
$p2.UseShellExecute = $false
[System.Diagnostics.Process]::Start($p2) | Out-Null
$p.WaitForExit(15000) | Out-Null
Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue

if ($script:bad.Count -gt 0) {
  Log "FAILED VERDICTS: $($script:bad -join ' | ')"
  exit 1
}
Log "DONE"
exit 0
