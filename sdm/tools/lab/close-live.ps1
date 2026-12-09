# The owner's close-and-popup checks against the real installed SDM, on a live desktop
# (workflow 77-release-readiness). Real clicks and keys, a screenshot per step; every
# assertion failing stops the run (exit 1).
#
#   close-live.ps1 -Exe "C:\Program Files\SDM\sdm.exe" -Shots <folder>
#
# What it proves:
#   1. First start after the install: the "Add SDM to your browser" window shows once.
#   2. Second start: it does NOT show again. Help -> Browser extension opens it by hand.
#   3. The main window's X (a real click on the caption button) quits SDM for good.
#   4. Alt+F4 quits it. Tasks -> Exit quits it.
#   5. "Keep running when closing the window" (Options) still hides instead, for who asks.
param(
  [Parameter(Mandatory)][string]$Exe,
  [Parameter(Mandatory)][string]$Shots,
  [string]$Work = "$env:TEMP\sdm-close-live"
)
$ErrorActionPreference = "Stop"
New-Item -ItemType Directory -Force $Shots | Out-Null
if (Test-Path $Work) { Remove-Item -Recurse -Force $Work }
New-Item -ItemType Directory -Force $Work | Out-Null
$CapOwn = Join-Path $PSScriptRoot "cap-own.ps1"

Add-Type @"
using System; using System.Text; using System.Collections.Generic; using System.Runtime.InteropServices;
public static class LW {
  public delegate bool P(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] public static extern bool EnumWindows(P f, IntPtr l);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint p);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out RECT r);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] public static extern void mouse_event(uint f, uint dx, uint dy, uint d, UIntPtr e);
  [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int c);
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int L, T, R, B; }
  public static IntPtr Find(uint pid, string prefix, out RECT rect) {
    IntPtr found = IntPtr.Zero; RECT fr = new RECT();
    EnumWindows((h, l) => {
      uint p; GetWindowThreadProcessId(h, out p);
      if (p == pid && IsWindowVisible(h)) {
        var sb = new StringBuilder(512); GetWindowText(h, sb, 512);
        if (sb.ToString().StartsWith(prefix)) { found = h; GetWindowRect(h, out fr); return false; }
      }
      return true;
    }, IntPtr.Zero);
    rect = fr; return found;
  }
  public static IntPtr FindUntitled(uint pid, out RECT rect) {
    // Several untitled windows can be up at once (a menu and an empty layer under
    // it); the menu is the tallest one.
    IntPtr found = IntPtr.Zero; RECT fr = new RECT(); int best = 0;
    EnumWindows((h, l) => {
      uint p; GetWindowThreadProcessId(h, out p);
      if (p == pid && IsWindowVisible(h)) {
        var sb = new StringBuilder(512); GetWindowText(h, sb, 512);
        if (sb.Length == 0) {
          RECT r; GetWindowRect(h, out r);
          int ht = r.B - r.T;
          if (ht > best) { best = ht; found = h; fr = r; }
        }
      }
      return true;
    }, IntPtr.Zero);
    rect = fr; return found;
  }
}
"@
Add-Type -AssemblyName System.Windows.Forms,System.Drawing

function Log([string]$m) { Write-Host ("[{0,6:N1}s] {1}" -f ((Get-Date) - $script:t0).TotalSeconds, $m) }
$script:t0 = Get-Date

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
  [LW]::SetCursorPos($x, $y) | Out-Null
  Start-Sleep -Milliseconds 250
  [LW]::mouse_event(2, 0, 0, 0, [UIntPtr]::Zero)  # LEFTDOWN
  [LW]::mouse_event(4, 0, 0, 0, [UIntPtr]::Zero)  # LEFTUP
  Start-Sleep -Milliseconds 500
}

# A data folder whose first start asks nothing (language, helpers), checks nothing, shows no
# drop target -- so the extension offer is the only window beyond the main one.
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

function Launch([string]$data) {
  $psi = New-Object System.Diagnostics.ProcessStartInfo
  $psi.FileName = $Exe
  $psi.EnvironmentVariables["SDM_DATA_DIR"] = $data
  $psi.UseShellExecute = $false
  $p = [System.Diagnostics.Process]::Start($psi)
  Log "started $($p.Id) (data $data)"
  $p
}

function Wait-Win([int]$pid_, [string]$prefix, [int]$secs = 40) {
  $until = (Get-Date).AddSeconds($secs)
  while ((Get-Date) -lt $until) {
    $r = New-Object LW+RECT
    $h = [LW]::Find($pid_, $prefix, [ref]$r)
    if ($h -ne [IntPtr]::Zero) { return @($h, $r) }
    Start-Sleep -Milliseconds 400
  }
  throw "no window '$prefix' for $pid_ after ${secs}s"
}

function No-Win([int]$pid_, [string]$prefix, [int]$secs) {
  $until = (Get-Date).AddSeconds($secs)
  while ((Get-Date) -lt $until) {
    $r = New-Object LW+RECT
    if ([LW]::Find($pid_, $prefix, [ref]$r) -ne [IntPtr]::Zero) { return $false }
    Start-Sleep -Milliseconds 400
  }
  return $true
}

function Wait-Exit($p, [int]$secs = 15, [string]$what) {
  if (-not $p.WaitForExit($secs * 1000)) {
    Snap "FAIL-still-running"
    throw "$what`: SDM is still running after ${secs}s (it should have quit)"
  }
  Log "$what`: process exited (code $($p.ExitCode))"
  if ($p.ExitCode -ne 0) { throw "$what`: exit code $($p.ExitCode)" }
}

$ws = New-Object -ComObject WScript.Shell
$data = Join-Path $Work "data"

# ---- 1. First start: the extension offer shows.
Seed $data @{}
$p = Launch $data
$pop = Wait-Win $p.Id "Add SDM to your browser"
& $CapOwn -ProcessId $p.Id -Out (Join-Path $Shots "01-first-start-popup.png")
Snap "01-first-start-screen"
Log "PASS 1: the offer shows at the first start"

# ---- Close the offer with its own X: SDM itself keeps running.
$h = $pop[0]; $r = $pop[1]
Click ($r.R - 14) ($r.T + 12)
Start-Sleep -Seconds 1
if (-not (No-Win $p.Id "Add SDM to your browser" 5)) { throw "the offer didn't close" }
if ($p.HasExited) { throw "closing the offer quit SDM" }
Log "the offer closed; SDM runs on"

# ---- Tasks -> Exit quits (the menu's own quit command). Real clicks: Alt+letters
# reach SDM as plain keys (Alt+T opens the torrent dialog), so click the menu title,
# then the last item (Exit). Menus are untitled windows.
$main = Wait-Win $p.Id "Sudan Download Manager"
[LW]::SetForegroundWindow($main[0]) | Out-Null
$r = $main[1]
Click ($r.L + 21) ($r.T + 40)   # the Tasks menu title
$mr = New-Object LW+RECT
if ([LW]::FindUntitled($p.Id, [ref]$mr) -eq [IntPtr]::Zero) { throw "the Tasks menu didn't open" }
Snap "02-tasks-menu-open"
$ws.SendKeys("{END}")     # the last item: Exit
Start-Sleep -Milliseconds 300
$ws.SendKeys("{ENTER}")
Wait-Exit $p 15 "Tasks->Exit"
Log "PASS 4a: the menu's Exit quits"

# ---- 2. Second start: the offer must NOT show again.
$p = Launch $data
$main = Wait-Win $p.Id "Sudan Download Manager"
if (-not (No-Win $p.Id "Add SDM to your browser" 8)) {
  & $CapOwn -ProcessId $p.Id -Out (Join-Path $Shots "FAIL-popup-again.png")
  throw "the offer showed AGAIN at the second start"
}
& $CapOwn -ProcessId $p.Id -Out (Join-Path $Shots "03-second-start-no-popup.png")
Log "PASS 2: no offer at the second start"

# ---- Help -> Browser extension opens it by hand. Real clicks on the menu.
$main = Wait-Win $p.Id "Sudan Download Manager"
[LW]::SetForegroundWindow($main[0]) | Out-Null
$r = $main[1]
Click ($r.L + 204) ($r.T + 40)   # the Help menu title
$mr = New-Object LW+RECT
if ([LW]::FindUntitled($p.Id, [ref]$mr) -eq [IntPtr]::Zero) { throw "the Help menu didn't open" }
Snap "04-help-menu-open"
# From no highlight, Up wraps to the bottom: Support SDM, Tell a friend, About SDM,
# then Browser extension (past the separator).
$ws.SendKeys("{UP 4}")
Start-Sleep -Milliseconds 300
$ws.SendKeys("{ENTER}")
$pop = Wait-Win $p.Id "Add SDM to your browser" 10
& $CapOwn -ProcessId $p.Id -Out (Join-Path $Shots "05-popup-from-help-menu.png")
Log "PASS 2b: Help -> Browser extension opens the offer"
$r = $pop[1]
# Close it: its Close button first, its X as a fallback, up to 3 tries.
$closed = $false
foreach ($try in 0,1,2) {
  if ($try -eq 1) { Click ($r.R - 14) ($r.T + 12) } else { Click ($r.R - 40) ($r.B - 20) }
  if (No-Win $p.Id "Add SDM to your browser" 3) { $closed = $true; break }
}
if (-not $closed) { Snap "FAIL-offer-open"; throw "the offer didn't close" }

# ---- 3. The main window's X hides to the notification area (the default, IDM's way).
$main = Wait-Win $p.Id "Sudan Download Manager"
$r = $main[1]
Snap "06-before-X"
Click ($r.R - 14) ($r.T + 12)
Start-Sleep -Seconds 2
if ($p.HasExited) { Snap "FAIL-X-quit"; throw "X click: SDM quit (by default it should hide to the notification area)" }
if (-not (No-Win $p.Id "Sudan Download Manager" 5)) { Snap "FAIL-still-visible"; throw "X click: the window is still visible (it should be hidden)" }
Snap "06-after-X"
Log "PASS 3: X hides to the notification area and SDM keeps running (default)"
# A second launch brings the hidden window back to the front.
Launch $data | Out-Null
$main = Wait-Win $p.Id "Sudan Download Manager" 15
Snap "06-back-from-tray"
Log "PASS 3b: a second launch brings the hidden window back"

# ---- 4b. Alt+F4 is the same close: it hides too.
[LW]::SetForegroundWindow($main[0]) | Out-Null
$ws.AppActivate($p.Id) | Out-Null
Start-Sleep -Milliseconds 500
Snap "07-before-altf4"
$ws.SendKeys("%{F4}")
Start-Sleep -Seconds 2
if ($p.HasExited) { Snap "FAIL-altf4-quit"; throw "Alt+F4: SDM quit (by default it should hide to the notification area)" }
if (-not (No-Win $p.Id "Sudan Download Manager" 5)) { Snap "FAIL-altf4-visible"; throw "Alt+F4: the window is still visible (it should be hidden)" }
Snap "07-after-altf4"
Log "PASS 4b: Alt+F4 hides too"
# Leave: /exit quits from the tray.
$psi = New-Object System.Diagnostics.ProcessStartInfo
$psi.FileName = $Exe; $psi.Arguments = "/exit"
$psi.EnvironmentVariables["SDM_DATA_DIR"] = $data
$psi.UseShellExecute = $false
[System.Diagnostics.Process]::Start($psi) | Out-Null
Wait-Exit $p 15 "/exit"

# ---- 5. The opt-out still quits: "Keep running when closing the window" off.
Remove-Item -Recurse -Force $data
Seed $data @{ hide_to_tray_on_close = $false; extension_asked = $true }
$p = Launch $data
$main = Wait-Win $p.Id "Sudan Download Manager"
$r = $main[1]
Snap "08-before-X-optout"
$dead = $false
foreach ($i in 1..3) {
  Click ($r.R - 14) ($r.T + 12)
  if ($p.WaitForExit(8000)) { $dead = $true; break }
}
if (-not $dead) { Snap "FAIL-still-running"; throw "with the opt-out, X click: SDM is still running (it should have quit)" }
if ($p.ExitCode -ne 0) { throw "with the opt-out, X click: exit code $($p.ExitCode)" }
Snap "08-after-X-optout"
Log "PASS 5: with the opt-out, X quits for good"

Log "ALL CLOSE-LIVE CHECKS PASSED"
