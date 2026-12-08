# The owner's update-alert check: the REAL SDM 1.0.0 (its release installer), told of a
# release 1.0.1 by a feed of its own (SDM_UPDATE_FEED, served on 127.0.0.1), must raise the
# "Check for updates" window by itself a few seconds after start, naming 1.0.1 with its
# Update now / page link. Screenshot proof; a missing window fails the run.
#
#   upd-alert.ps1 -Setup <path of the 1.0.0 SDM-setup.exe> -Shots <folder>
param(
  [Parameter(Mandatory)][string]$Setup,
  [Parameter(Mandatory)][string]$Shots,
  [string]$Work = "$env:TEMP\sdm-upd-alert",
  [int]$Port = 8310
)
$ErrorActionPreference = "Stop"
New-Item -ItemType Directory -Force $Shots | Out-Null
if (Test-Path $Work) { Remove-Item -Recurse -Force $Work }
New-Item -ItemType Directory -Force $Work | Out-Null
$CapOwn = Join-Path $PSScriptRoot "cap-own.ps1"

function Log([string]$m) { Write-Host ("[{0,6:N1}s] {1}" -f ((Get-Date) - $script:t0).TotalSeconds, $m) }
$script:t0 = Get-Date

# ---- The fake "latest release" feed: 1.0.1, as the real release will look.
# A hosts-file name, not an IP literal: 1.0.0's own DNS path resolves names through
# getaddrinfo, and a name keeps the feed reachable whatever the DNS setting is.
$feed = Join-Path $Work "feed"
New-Item -ItemType Directory -Force $feed | Out-Null
$feedHost = "sdm-feed.test"
$hosts = "$env:WINDIR\System32\drivers\etc\hosts"
Add-Content -Encoding ascii $hosts "`n127.0.0.1 $feedHost"
$base = "http://${feedHost}:$Port"
$latest = @{
  tag_name = "v1.0.1"
  published_at = "2026-12-08T12:00:00Z"
  html_url = "https://github.com/softara1/sdm/releases/tag/v1.0.1"
  body = "SDM 1.0.1: the X button closes the window for good, the Edge Add-ons page, faster flaky downloads."
  assets = @(
    @{ name = "SDM-1.0.1-setup.exe"; browser_download_url = "$base/files/SDM-1.0.1-setup.exe" },
    @{ name = "SHA256SUMS.txt"; browser_download_url = "$base/files/SHA256SUMS.txt" },
    @{ name = "SHA256SUMS.txt.sig"; browser_download_url = "$base/files/SHA256SUMS.txt.sig" }
  )
}
$latest | ConvertTo-Json -Depth 5 | Set-Content -Encoding utf8 (Join-Path $feed "latest.json")

# ---- Serve it locally, answered inline between window polls (no jobs, no threads).
# The prefix takes any Host header: the feed's name is ours.
$listener = New-Object System.Net.HttpListener
$listener.Prefixes.Add("http://+:$Port/")
$listener.Start()
function Serve-Once([int]$ms) {
  $until = (Get-Date).AddMilliseconds($ms)
  while ((Get-Date) -lt $until) {
    if (-not $listener.IsListening) { return }
    $task = $listener.GetContextAsync()
    while (-not $task.Wait(200)) { if ((Get-Date) -ge $until) { return } }
    $c = $task.Result
    $path = Join-Path $feed ($c.Request.Url.AbsolutePath.Trim('/').Replace('/', '\'))
    if (Test-Path $path) {
      $bytes = [System.IO.File]::ReadAllBytes($path)
      $c.Response.OutputStream.Write($bytes, 0, $bytes.Length)
      Log "feed: GET $($c.Request.Url.AbsolutePath) -> 200"
    } else {
      $c.Response.StatusCode = 404
      Log "feed: GET $($c.Request.Url.AbsolutePath) -> 404"
    }
    $c.Response.Close()
  }
}

# ---- The feed must answer: fetch it through the listener before SDM is in the room.
$wc = New-Object System.Net.WebClient
$task = $wc.DownloadStringTaskAsync("$base/latest.json")
while (-not $task.IsCompleted) { Serve-Once 300 }
if ($task.Result -notmatch 'v1.0.1') { throw "the feed didn't answer its own check" }
Log "feed answers at $base/latest.json"

# ---- Install 1.0.0 silently (PrivilegesRequired=lowest: per-user, under %LOCALAPPDATA%).
Log "installing SDM 1.0.0 from $Setup"
Start-Process $Setup -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',"/LOG=$Work\install.log" -Wait
$Exe = @("$env:LOCALAPPDATA\Programs\SDM\sdm.exe", "C:\Program Files\SDM\sdm.exe") |
  Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $Exe) { Get-Content "$Work\install.log" -Tail 20; throw "1.0.0 didn't install" }
Log "installed at $Exe"

# ---- Its own data folder: nothing else asks (language, helpers, extension offer off).
$data = Join-Path $Work "data"
New-Item -ItemType Directory -Force $data | Out-Null
@{
  next_id = 1; items = @(); version = 2
  settings = @{
    language = "en"; language_asked = $true; helpers_asked = $true
    extension_never_ask = $true; drop_target = $false
    torrent_dht = $false; torrent_lsd = $false; torrent_upnp = $false; torrent_incoming = $false
  }
} | ConvertTo-Json -Depth 5 | Set-Content -Encoding utf8 (Join-Path $data "downloads.json")

# ---- Start 1.0.0 with the feed; the automatic check (a few seconds after start) must raise
# the updates window on its own.
$psi = New-Object System.Diagnostics.ProcessStartInfo
$psi.FileName = $Exe
$psi.EnvironmentVariables["SDM_DATA_DIR"] = $data
$psi.EnvironmentVariables["SDM_UPDATE_FEED"] = "$base/latest.json"
$psi.UseShellExecute = $false
$p = [System.Diagnostics.Process]::Start($psi)
Log "1.0.0 started ($($p.Id)); waiting for the updates window"

Add-Type @"
using System; using System.Text; using System.Runtime.InteropServices;
public static class AW {
  public delegate bool P(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] public static extern bool EnumWindows(P f, IntPtr l);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint p);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  public static bool Has(uint pid, string prefix) {
    bool found = false;
    EnumWindows((h, l) => {
      uint q; GetWindowThreadProcessId(h, out q);
      if (q == pid && IsWindowVisible(h)) {
        var sb = new StringBuilder(512); GetWindowText(h, sb, 512);
        if (sb.ToString().StartsWith(prefix)) { found = true; return false; }
      }
      return true;
    }, IntPtr.Zero);
    return found;
  }
}
"@

$found = $false
$until = (Get-Date).AddSeconds(45)
while ((Get-Date) -lt $until) {
  Serve-Once 400
  if ([AW]::Has($p.Id, "Check for updates")) { $found = $true; break }
}
if (-not $found) {
  & $CapOwn -ProcessId $p.Id -Out (Join-Path $Shots "FAIL-no-update-window.png") -ErrorAction SilentlyContinue
  Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
  $listener.Stop()
  $applog = Join-Path $data "logs\sdm.log"
  if (Test-Path $applog) { Log "app log tail:"; Get-Content $applog -Tail 40 | ForEach-Object { Write-Host "  $_" } }
  else { Log "no app log at $applog" }
  throw "1.0.0 never raised the updates window for the 1.0.1 feed"
}
Start-Sleep -Seconds 2
& $CapOwn -ProcessId $p.Id -Out (Join-Path $Shots "10-update-alert-100-sees-101.png")
Log "PASS: 1.0.0 raised the updates window for 1.0.1 on its own"

Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
$listener.Stop()
Log "DONE"
