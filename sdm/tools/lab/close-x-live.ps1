# The X button, IDM's way (the owner's choice, 2026-12-09), proven on the built installer:
#   A. Default: X hides SDM to the notification area and it keeps running; the window comes
#      back from the icon's own menu (Open SDM); and a host handoff (u32 LE length + JSON on
#      stdin, exactly as the browser hands it) lands while hidden.
#   B. The icon kept in the OVERFLOW (the owner's machine's case, 2026-12-11): the shell
#      answers S_FALSE for it, which tray-icon's rect() read as "no icon", so X minimized to
#      the taskbar instead of hiding. Forced here (IsPromoted=0, explorer restarted): X must
#      hide, not minimize, and the window must come back from the icon's own menu through the
#      overflow pane.
#   C. With Options > General > "Keep running when closing the window" OFF: X quits for good;
#      the next browser download starts SDM again (the host starts it if needed), so capture is
#      not lost after a quit.
# No product code touched: this drives the built installer only.
#
#   close-x-live.ps1 -Setup <SDM-setup.exe> -Shots <folder>
param(
  [Parameter(Mandatory)][string]$Setup,
  [Parameter(Mandatory)][string]$Shots,
  [string]$Work = "$env:TEMP\sdm-close-x"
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
  public static bool OverflowOpen() {
    IntPtr h = FindWindowW("NotifyIconOverflowWindow", null);
    return h != IntPtr.Zero && IsWindowVisible(h);
  }
}
"@
Add-Type -AssemblyName System.Windows.Forms,System.Drawing

# tray.rs TRAY_ICON_GUID: the shell answers for the icon by it (0 shown, 1 overflow, <0 none).
$TrayGuid = [Guid]"3c9f1a7b-5d2e-48b4-9f61-7a2c3d4e5f60"
function Icon-Query {
  $r = New-Object XW+RECT
  $hr = [XW]::IconRect($TrayGuid, [ref]$r)
  return @($hr, $r)
}
function Log-Icon([string]$when) {
  $q = Icon-Query
  $s = $q[0]
  # Windows 11 answers S_OK with the chevron's rect even for an icon kept in the overflow, so
  # the code can't tell where it sits from this alone; the restore log lines say which place
  # the icon was actually found in.
  $where = if ($s -eq 0) { "the shell has it (S_OK)" } elseif ($s -eq 1) { "the shell has it in the overflow (S_FALSE)" } else { "NOT PRESENT (hr=$s)" }
  Log "icon ${when}: $where"
  return $s
}

function Snap([string]$name) {
  Start-Sleep -Milliseconds 600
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

# The tray menu's window (class #32768), open and visible.
function Menu-Open {
  $h = [XW]::FindWindowW("#32768", $null)
  return ($h -ne [IntPtr]::Zero -and [XW]::IsWindowVisible($h))
}

# SDM's icon inside the overflow pane, by its tooltip, via UI Automation.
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

# The tray menu's first item ("Open SDM"), clicked directly: synthetic clicks don't hand the
# menu keyboard focus, so SendKeys is unreliable (it typed into the terminal in one run).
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

# Restore from the notification-area icon itself: find the icon by its tooltip through UI
# Automation (Control View skips the hidden main window, so a name match is the tray icon).
# Not found: the icon is under the arrow, so click the shell rect (the chevron then) to open
# the pane and look again. A left click on the icon opens its menu (menu_on_left_click);
# then the menu's first item, "Open SDM", is clicked directly.
function Restore-FromIcon {
  $icon = Find-SdmTrayIcon
  if (-not $icon) {
    $q = Icon-Query
    if ($q[0] -lt 0) { Log "no icon to click (hr=$($q[0]))"; return $false }
    Click-Rect $q[1]
    Start-Sleep -Seconds 2
    $icon = Find-SdmTrayIcon
    if (-not $icon) { Log "SDM's icon not found in the visible area nor the overflow pane"; return $false }
    Log "the icon was under the arrow; found in the overflow pane"
  } else { Log "the icon is clickable in the visible notification area" }
  $b = $icon.Current.BoundingRectangle
  Click ([int]($b.X + $b.Width / 2)) ([int]($b.Y + $b.Height / 2))
  Start-Sleep -Seconds 2
  Click-FirstMenuItem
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
# The icon into the overflow, as on the owner's machine: IsPromoted=0, then the shell
# restarted so the icon is added again with it. The app's own one-minute promotion run
# (tray_born) must be over first, or it sets IsPromoted back.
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
function Quit-Sdm($proc) {
  $psi = New-Object System.Diagnostics.ProcessStartInfo
  $psi.FileName = $script:Exe; $psi.Arguments = "/exit"
  $psi.UseShellExecute = $false
  [System.Diagnostics.Process]::Start($psi) | Out-Null
  $proc.WaitForExit(15000) | Out-Null
  Start-Sleep -Seconds 2
}
# A download handed exactly as the browser hands it: u32 LE length + JSON on the host's stdin.
# The host serves only our own extension's caller (browsers pass its identity as arguments;
# Firefox: the manifest's path, then the add-on ID), so the call passes the same.
function Host-Handoff([string]$json) {
  $psi = New-Object System.Diagnostics.ProcessStartInfo
  $psi.FileName = "$env:LOCALAPPDATA\Programs\SDM\sdm-nmhost.exe"
  $psi.Arguments = '"C:\lab\firefox.json" "integration@sdm.softara"'
  $psi.RedirectStandardInput = $true
  $psi.RedirectStandardOutput = $true
  $psi.RedirectStandardError = $true
  $psi.UseShellExecute = $false
  $h = [System.Diagnostics.Process]::Start($psi)
  $bytes = [Text.Encoding]::UTF8.GetBytes($json)
  $h.StandardInput.BaseStream.Write([BitConverter]::GetBytes([uint32]$bytes.Length), 0, 4)
  $h.StandardInput.BaseStream.Write($bytes, 0, $bytes.Length)
  $h.StandardInput.BaseStream.Flush()
  $h.StandardInput.Close()
  $lenBuf = New-Object byte[] 4
  $read = $h.StandardOutput.BaseStream.Read($lenBuf, 0, 4)
  if ($read -lt 4) { return "<no reply>" }
  $n = [BitConverter]::ToUInt32($lenBuf, 0)
  $out = New-Object byte[] $n
  $got = 0
  while ($got -lt $n) { $got += $h.StandardOutput.BaseStream.Read($out, $got, $n - $got) }
  $h.WaitForExit(20000) | Out-Null
  if ($n -eq 0) { return "<empty; stderr: $($h.StandardError.ReadToEnd())>" }
  [Text.Encoding]::UTF8.GetString($out)
}

# ---- Install THIS BUILD silently.
Log "installing this build from $Setup"
Start-Process $Setup -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',"/LOG=$Work\install.log" -Wait
$script:Exe = @("$env:LOCALAPPDATA\Programs\SDM\sdm.exe", "C:\Program Files\SDM\sdm.exe") |
  Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $script:Exe) { Get-Content "$Work\install.log" -Tail 20; throw "the build didn't install" }
Log "installed at $script:Exe ($((Get-Item $script:Exe).VersionInfo.ProductVersion))"

$data = Join-Path $Work "data"
$dl = '{"url":"http://127.0.0.1:9/x-button-proof.bin","filename":"x-button-proof.bin","explicit":true}'

# ---- A. Default (IDM's way): X hides to the notification area; the icon's own menu brings
# the window back; capture lands while hidden.
Seed $data @{ extension_asked = $true }
$p = Start-Sdm $data
$main = Wait-Win $p 30
$r = $main[1]
Log-Icon "after start"
Snap "01-default-main-window"
Click ($r.R - 14) ($r.T + 12)
Start-Sleep -Seconds 3
Verdict (-not $p.HasExited) "A1: with the default settings, X keeps SDM running (IDM's way)"
$stillVisible = [XW]::AnyVisible($p.Id)
Verdict (-not $stillVisible) "A2: the window is hidden (nothing visible of the process)"
Log-Icon "after X"
Snap "02-default-after-X-hidden"
$ok = Restore-FromIcon
$back = Try-WaitWin $p 25
Verdict ($ok -and $null -ne $back) "A3: the window is back from the tray icon's own menu (Open SDM)"
Snap "03-restored-from-icon"
Click ($r.R - 14) ($r.T + 12)
Start-Sleep -Seconds 3
$stillVisible = [XW]::AnyVisible($p.Id)
Verdict (-not $stillVisible) "A4: hidden again for the handoff check"
$reply = Host-Handoff $dl
Log "host reply while hidden: $reply"
Start-Sleep -Seconds 5
Verdict ($reply -match '"ok"\s*:\s*true') "A5: the host accepted a download while SDM is hidden in the tray"
Snap "04-hidden-capture-dialog"
Quit-Sdm $p

# ---- B. The icon in the OVERFLOW (the owner's machine's case): X must hide, not minimize to
# the taskbar, and the window must come back from the icon's own menu through the pane.
Remove-Item -Recurse -Force $data
Seed $data @{ extension_asked = $true }
$p = Start-Sdm $data
$main = Wait-Win $p 30
$r = $main[1]
Log "waiting out the app's own one-minute promotion run before demoting the icon"
Start-Sleep -Seconds 65
Force-Overflow
$until = (Get-Date).AddSeconds(25)
while ((Icon-Query)[0] -lt 0 -and (Get-Date) -lt $until) { Start-Sleep -Seconds 1 }
$s = Log-Icon "after demotion"
Verdict ($s -ge 0) "B0: the icon is still in the notification area (shown or overflow)"
Click ($r.R - 14) ($r.T + 12)
Start-Sleep -Seconds 3
Verdict (-not $p.HasExited) "B1: with the icon in the overflow, X keeps SDM running"
$stillVisible = [XW]::AnyVisible($p.Id)
Verdict (-not $stillVisible) "B2: with the icon in the overflow, X hides the window (no minimize-to-taskbar)"
Log-Icon "after X"
Snap "05-overflow-after-X-hidden"
$ok = Restore-FromIcon
$back = Try-WaitWin $p 25
Verdict ($ok -and $null -ne $back) "B3: from the overflow, the window is back from the tray icon's own menu (Open SDM)"
Snap "06-overflow-restored-from-icon"
Quit-Sdm $p

# ---- C. Opt-out ("Keep running when closing the window" off): X quits; the next browser
# download starts SDM again, so capture is not lost after a quit.
Remove-Item -Recurse -Force $data
Seed $data @{ hide_to_tray_on_close = $false; extension_asked = $true }
$p2 = Start-Sdm $data
$main2 = Wait-Win $p2 30
$r2 = $main2[1]
Snap "07-optout-main-window"
$dead = $false
foreach ($i in 1..3) {
  Click ($r2.R - 14) ($r2.T + 12)
  if ($p2.WaitForExit(8000)) { $dead = $true; break }
}
Verdict $dead "C1: with the opt-out, X quits SDM (process exited, code $($p2.ExitCode))"
Snap "08-optout-after-X"
$gone = -not (Get-Process sdm -ErrorAction SilentlyContinue)
Verdict $gone "C2: no sdm.exe left running after X"
$reply2 = Host-Handoff $dl
Log "host reply with SDM down: $reply2"
Start-Sleep -Seconds 6
$back = Get-Process sdm -ErrorAction SilentlyContinue
Verdict ($reply2 -match '"ok"\s*:\s*true') "C3: the browser's host accepted the download (ok:true)"
Verdict ($null -ne $back) "C3b: SDM started again for the handoff (capture survives a quit)"
if ($back) {
  Start-Sleep -Seconds 4
  Snap "09-after-quit-capture-restarts-sdm"
}
Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue

if ($script:bad.Count -gt 0) {
  Log "FAILED VERDICTS: $($script:bad -join ' | ')"
  exit 1
}
Log "DONE"
exit 0
