# The owner's X-button question (2026-12-09), answered on the RELEASED 1.0.1 installer:
#   A. Default: X quits SDM for good. Proof: process exits, window gone. Then the browser's
#      own native host is handed a download exactly as the browser hands it (u32 LE length +
#      JSON on stdin): SDM starts again and takes it, so capture is not lost after a quit.
#   B. With Options > General > "Keep running when closing the window" ON: X hides the window,
#      SDM keeps running. Proof: process alive, no visible main window, and a host handoff
#      lands while hidden.
# No product code touched: this drives the released installer only.
#
#   close-x-live.ps1 -Setup <SDM-1.0.1-setup.exe> -Shots <folder>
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
  [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] public static extern void mouse_event(uint f, uint dx, uint dy, uint d, UIntPtr e);
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int L, T, R, B; }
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
}
"@
Add-Type -AssemblyName System.Windows.Forms,System.Drawing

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

# ---- Install the RELEASED 1.0.1 silently.
Log "installing the released SDM 1.0.1 from $Setup"
Start-Process $Setup -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',"/LOG=$Work\install.log" -Wait
$script:Exe = @("$env:LOCALAPPDATA\Programs\SDM\sdm.exe", "C:\Program Files\SDM\sdm.exe") |
  Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $script:Exe) { Get-Content "$Work\install.log" -Tail 20; throw "1.0.1 didn't install" }
Log "installed at $script:Exe ($((Get-Item $script:Exe).VersionInfo.ProductVersion))"

$data = Join-Path $Work "data"
$dl = '{"url":"http://127.0.0.1:9/x-button-proof.bin","filename":"x-button-proof.bin","explicit":true}'

# ---- A. Default: X quits.
Seed $data @{ extension_asked = $true }
$p = Start-Sdm $data
$main = Wait-Win $p 30
$r = $main[1]
Snap "01-default-main-window"
$dead = $false
foreach ($i in 1..3) {
  Click ($r.R - 14) ($r.T + 12)
  if ($p.WaitForExit(8000)) { $dead = $true; break }
}
Verdict $dead "A1: with the default settings, X quits SDM (process exited, code $($p.ExitCode))"
Snap "02-default-after-X"
$gone = -not (Get-Process sdm -ErrorAction SilentlyContinue)
Verdict $gone "A2: no sdm.exe left running after X"

# ---- A3. The browser's host hands a download with SDM down: it starts SDM and takes it.
$reply = Host-Handoff $dl
Log "host reply with SDM down: $reply"
Start-Sleep -Seconds 6
$back = Get-Process sdm -ErrorAction SilentlyContinue
Verdict ($reply -match '"ok"\s*:\s*true') "A3: the browser's host accepted the download (ok:true)"
Verdict ($null -ne $back) "A3b: SDM started again for the handoff (capture survives a quit)"
if ($back) {
  Start-Sleep -Seconds 4
  Snap "03-after-quit-capture-restarts-sdm"
}
Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep -Seconds 2

# ---- B. Opt-in on: X hides, SDM keeps running, capture lands while hidden.
Remove-Item -Recurse -Force $data
Seed $data @{ keep_running_on_close = $true; extension_asked = $true }
$p2 = Start-Sdm $data
$main2 = Wait-Win $p2 30
$r2 = $main2[1]
Snap "04-optin-main-window"
Click ($r2.R - 14) ($r2.T + 12)
Start-Sleep -Seconds 3
Verdict (-not $p2.HasExited) "B1: with 'Keep running when closing the window' on, X keeps SDM running"
$stillVisible = [XW]::AnyVisible($p2.Id)
Verdict (-not $stillVisible) "B2: the window is hidden (nothing visible of the process)"
Snap "05-optin-after-X-hidden"
$reply2 = Host-Handoff $dl
Log "host reply while hidden: $reply2"
Start-Sleep -Seconds 5
Verdict ($reply2 -match '"ok"\s*:\s*true') "B3: the host accepted a download while SDM is hidden in the tray"
Snap "06-hidden-capture-dialog"
$psi = New-Object System.Diagnostics.ProcessStartInfo
$psi.FileName = $script:Exe; $psi.Arguments = "/exit"
$psi.UseShellExecute = $false
[System.Diagnostics.Process]::Start($psi) | Out-Null
$p2.WaitForExit(15000) | Out-Null

if ($script:bad.Count -gt 0) {
  Log "FAILED VERDICTS: $($script:bad -join ' | ')"
  exit 1
}
Log "DONE"
