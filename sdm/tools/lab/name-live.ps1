# Save As name for a tokenized address that redirects and names the file in Content-Disposition
# (ilovepdf case): what the extension hands over BEFORE (the address name) and AFTER (nothing, so
# the app asks the server) in the Download File Info dialog. Drives the built installer.
param(
  [Parameter(Mandatory)][string]$Setup,
  [Parameter(Mandatory)][string]$Shots,
  [string]$Work = "$env:TEMP\sdm-name", [Parameter(Mandatory)][string]$Lab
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


Log "installing $Setup"
Start-Process $Setup -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',"/LOG=$Work\install.log" -Wait
$script:Exe = @("$env:LOCALAPPDATA\Programs\SDM\sdm.exe", "C:\Program Files\SDM\sdm.exe") | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $script:Exe) { throw "did not install" }
$srv = Start-Process -PassThru -WindowStyle Hidden $Lab -ArgumentList "--bind 127.0.0.1:8123"
Start-Sleep -Seconds 2
$token = "7d4cj7tslftzy2lAxxm3g8n8dp9ssp8Amvqp3tp4hfAtnd20ynl1"
$real = "DOC-20260907-WA0023-1.pdf"
$final = "http://127.0.0.1:8123/gen/20000/${token}?cd=$real"
$to = [uri]::EscapeDataString($final)
$addr = "http://127.0.0.1:8123/redirect?to=$to"
Log "address: $addr"
$cases = @(
  @{ n = "01-before-extension-sends-address-name"; f = $token + ".pdf"; why = "old extension: name read off the address" },
  @{ n = "02-after-extension-sends-no-name"; f = ""; why = "fixed extension: the app asks the server" },
  @{ n = "03-browser-named-download-unchanged"; f = $real; why = "downloads the browser already named" }
)
foreach ($c in $cases) {
  $data = Join-Path $Work ("data-" + $c.n)
  Seed $data @{ extension_asked = $true }
  $p = Start-Sdm $data
  Wait-Win $p 30 | Out-Null
  $json = (@{ url = $addr; filename = $c.f; explicit = $true } | ConvertTo-Json -Compress)
  $reply = Host-Handoff $json
  Log "$($c.why): $reply"
  Start-Sleep -Seconds 7
  Snap $c.n
  Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
  Start-Sleep -Seconds 2
}
Stop-Process -Id $srv.Id -Force -ErrorAction SilentlyContinue
Log "DONE"
