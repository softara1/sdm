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
  [string]$NewExe = "",
  [int]$Port = 8310,
  # -RealFeed: no lab feed, no SDM_UPDATE_FEED: 1.0.0 asks api.github.com itself, the check an
  # installed copy does at home. Phase 3 (this build) is skipped: no release newer than the
  # live latest exists to find.
  [switch]$RealFeed
)
$ErrorActionPreference = "Stop"
New-Item -ItemType Directory -Force $Shots | Out-Null
if (Test-Path $Work) { Remove-Item -Recurse -Force $Work }
New-Item -ItemType Directory -Force $Work | Out-Null
$CapOwn = Join-Path $PSScriptRoot "cap-own.ps1"


function Log([string]$m) { Write-Host ("[{0,6:N1}s] {1}" -f ((Get-Date) - $script:t0).TotalSeconds, $m) }
$script:t0 = Get-Date

# The just-installed build of this branch is kept aside whole: 1.0.0's silent install below
# lands on the same per-user path, and phase 3 must run this build, not 1.0.0 again.
if ($NewExe) {
  $keep = Join-Path $Work "new-build"
  Copy-Item (Split-Path $NewExe -Parent) $keep -Recurse -Force
  $NewExe = Join-Path $keep (Split-Path $NewExe -Leaf)
  Log "this build kept aside at $NewExe"
}

# ---- Diagnostics: the app's fetch to the local feed must say why it failed, when it does.
foreach ($v in 'HTTP_PROXY','HTTPS_PROXY','ALL_PROXY','NO_PROXY','http_proxy','https_proxy','all_proxy','no_proxy') {
  $val = [Environment]::GetEnvironmentVariable($v)
  if ($val) { Log "env $v=$val" }
}
try { Log "winhttp proxy: $(((netsh winhttp show proxy) | Select-Object -Skip 3) -join ' | ')" } catch { }

# ---- The fake "latest release" feed: 1.0.1, as the real release will look.
# An IP literal: no name to resolve, so the app's own DNS path can't keep it from the feed
# (the hosts-file name never produced a single request). -RealFeed skips all of it.
$feed = Join-Path $Work "feed"
if (-not $RealFeed) {
New-Item -ItemType Directory -Force $feed | Out-Null
$base = "http://127.0.0.1:$Port"
$latest = @{
  tag_name = "v1.0.2"
  published_at = "2026-12-09T12:00:00Z"
  html_url = "https://github.com/softara1/sdm/releases/tag/v1.0.2"
  body = "## العربية`n- زر الإغلاق X بيخفي البرنامج جنب الساعة ويفضل شغال.`n- سجل «ما الجديد» بيظهر بلغة واجهتك.`n## English`n- The X button hides SDM to the notification area; it keeps running.`n- The what's-new notes come in your interface's language."
  assets = @(
    @{ name = "SDM-1.0.2-setup.exe"; browser_download_url = "$base/files/SDM-1.0.2-setup.exe" },
    @{ name = "SHA256SUMS.txt"; browser_download_url = "$base/files/SHA256SUMS.txt" },
    @{ name = "SHA256SUMS.txt.sig"; browser_download_url = "$base/files/SHA256SUMS.txt.sig" }
  )
}
$latest | ConvertTo-Json -Depth 5 | Set-Content -Encoding utf8 (Join-Path $feed "latest.json")
# Phase 3 runs this build, which IS 1.0.2: a 1.0.2 feed is not newer for it, so its own check
# needs a next version of its own (1.0.3) or the window rightly stays down.
$next = @{}
$latest.GetEnumerator() | ForEach-Object { $next[$_.Key] = $_.Value }
$next.tag_name = "v1.0.3"
$next.body = "## العربية`n- نسخة مختبر 1.0.3: التحديث الذاتي يراها أحدث.`n## English`n- A 1.0.3 lab release, so the newest build's own check has a newer to find."
$next | ConvertTo-Json -Depth 5 | Set-Content -Encoding utf8 (Join-Path $feed "latest-next.json")
}

# ---- Serve it locally, answered inline between window polls (no jobs, no threads).
# The prefix takes any Host header: the feed's name is ours.
$listener = $null
if (-not $RealFeed) {
  $listener = New-Object System.Net.HttpListener
  $listener.Prefixes.Add("http://+:$Port/")
  $listener.Start()
}
# One pending GetContextAsync, kept across calls: every pending task stays registered with the
# listener, and an abandoned one would still swallow the next arriving request, which then is
# never answered (that is why the app's check read "operation timed out" with zero requests).
$script:pendingGet = $null
function Serve-Once([int]$ms) {
  if ($null -eq $listener) { Start-Sleep -Milliseconds $ms; return }
  $until = (Get-Date).AddMilliseconds($ms)
  while ((Get-Date) -lt $until) {
    if (-not $listener.IsListening) { return }
    if ($null -eq $script:pendingGet) { $script:pendingGet = $listener.GetContextAsync() }
    if (-not $script:pendingGet.Wait(200)) { continue }
    try { $c = $script:pendingGet.Result } catch { $script:pendingGet = $null; continue }
    $script:pendingGet = $null
    $path = Join-Path $feed ($c.Request.Url.AbsolutePath.Trim('/').Replace('/', '\'))
    try {
      if (Test-Path $path) {
        $bytes = [System.IO.File]::ReadAllBytes($path)
        $c.Response.ContentLength64 = $bytes.Length
        $c.Response.OutputStream.Write($bytes, 0, $bytes.Length)
        if ($c.Request.Url.AbsolutePath -match '^/latest(-next)?\.json$') { $script:gets++ }
        Log "feed: GET $($c.Request.Url.AbsolutePath) -> 200"
      } else {
        $c.Response.StatusCode = 404
        Log "feed: GET $($c.Request.Url.AbsolutePath) -> 404"
      }
      $c.Response.Close()
    } catch { Log "feed: answering $($c.Request.Url.AbsolutePath) failed: $_" }
  }
}

if (-not $RealFeed) {
  # ---- The feed must answer: fetch it through the listener before SDM is in the room.
  $wc = New-Object System.Net.WebClient
  $task = $wc.DownloadStringTaskAsync("$base/latest.json")
  while (-not $task.IsCompleted) { Serve-Once 300 }
  if ($task.Result -notmatch 'v1.0.2') { throw "the feed didn't answer its own check" }
  Log "feed answers at $base/latest.json"
}

# ---- Install 1.0.0 silently (PrivilegesRequired=lowest: per-user, under %LOCALAPPDATA%).
Log "installing SDM 1.0.0 from $Setup"
Start-Process $Setup -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',"/LOG=$Work\install.log" -Wait
$Exe = @("$env:LOCALAPPDATA\Programs\SDM\sdm.exe", "C:\Program Files\SDM\sdm.exe") |
  Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $Exe) { Get-Content "$Work\install.log" -Tail 20; throw "1.0.0 didn't install" }
Log "installed at $Exe"

# ---- Data folders whose first start asks nothing (language, helpers, the offer off), with
# the update check left ON (its default).
function Seed([string]$dir, [string]$offerKey, [string]$lang = "en") {
  New-Item -ItemType Directory -Force $dir | Out-Null
  $s = @{
    language = $lang; language_asked = $true; helpers_asked = $true
    drop_target = $false
    torrent_dht = $false; torrent_lsd = $false; torrent_upnp = $false; torrent_incoming = $false
  }
  $s[$offerKey] = $true
  @{ next_id = 1; items = @(); version = 2; settings = $s } |
    ConvertTo-Json -Depth 5 | Set-Content -Encoding utf8 (Join-Path $dir "downloads.json")
}

Add-Type @"
using System; using System.Text; using System.Runtime.InteropServices;
public static class AW {
  public delegate bool P(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] public static extern bool EnumWindows(P f, IntPtr l);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint p);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out RECT r);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] public static extern void mouse_event(uint f, uint dx, uint dy, uint d, UIntPtr e);
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int L, T, R, B; }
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
}
"@

function Click([int]$x, [int]$y) {
  [AW]::SetCursorPos($x, $y) | Out-Null
  Start-Sleep -Milliseconds 250
  [AW]::mouse_event(2, 0, 0, 0, [UIntPtr]::Zero)
  [AW]::mouse_event(4, 0, 0, 0, [UIntPtr]::Zero)
  Start-Sleep -Milliseconds 500
}

$script:gets = 0
$script:bad = @()
function Verdict([bool]$ok, [string]$what) {
  if ($ok) { Log "OK: $what" } else { Log "FAILED: $what"; $script:bad += $what }
}

function Start-Sdm([string]$exePath, [string]$dataDir, [string]$feedName = "latest.json") {
  $psi = New-Object System.Diagnostics.ProcessStartInfo
  $psi.FileName = $exePath
  $psi.EnvironmentVariables["SDM_DATA_DIR"] = $dataDir
  if (-not $RealFeed) { $psi.EnvironmentVariables["SDM_UPDATE_FEED"] = "$base/$feedName" }
  $psi.UseShellExecute = $false
  [System.Diagnostics.Process]::Start($psi)
}

function Wait-UpdatesWin($proc, [int]$secs, [string]$title = "Check for updates") {
  $until = (Get-Date).AddSeconds($secs)
  while ((Get-Date) -lt $until) {
    Serve-Once 400
    if ([AW]::Has($proc.Id, $title)) { return $true }
  }
  return $false
}

function App-Log([string]$dataDir) {
  $applog = Join-Path $dataDir "logs\sdm.log"
  if (Test-Path $applog) { Log "app log tail:"; Get-Content $applog -Tail 40 | ForEach-Object { Write-Host "  $_" } }
}

# ---- 1. The real 1.0.0: does its automatic check raise the updates window for 1.0.1?
$data = Join-Path $Work "data"
Seed $data "extension_never_ask"
$p = Start-Sdm $Exe $data
Log "1.0.0 started ($($p.Id)); 30s for its automatic check"
$auto = Wait-UpdatesWin $p 30
Verdict $auto "1.0.0 raises the updates window on its own when 1.0.2 exists"
if ($auto) {
  Start-Sleep -Seconds 2
  Serve-Once 300
  & $CapOwn -ProcessId $p.Id -Out (Join-Path $Shots "10-update-alert-100-sees-102.png")
} else {
  & $CapOwn -ProcessId $p.Id -Out (Join-Path $Shots "11-no-auto-window-in-100.png") -ErrorAction SilentlyContinue
  # ---- 2. The manual path: Help -> Check for updates. Its window says why, when a check fails.
  $r = New-Object AW+RECT
  $h = [AW]::Find($p.Id, "Sudan Download Manager", [ref]$r)
  if ($h -eq [IntPtr]::Zero) { throw "1.0.0's main window is gone" }
  [AW]::SetForegroundWindow($h) | Out-Null
  Click ($r.L + 204) ($r.T + 40)   # the Help menu title
  Start-Sleep -Milliseconds 800
  & $CapOwn -ProcessId $p.Id -Out (Join-Path $Shots "12-100-help-menu.png") -ErrorAction SilentlyContinue
  $ws = New-Object -ComObject WScript.Shell
  $ws.SendKeys("{UP 4}")           # Support SDM, Tell a friend, About SDM, then Check for updates
  Start-Sleep -Milliseconds 300
  $ws.SendKeys("{ENTER}")
  $manual = Wait-UpdatesWin $p 20
  Verdict $manual "1.0.0's Help -> Check for updates opens the updates window"
  # The check has 20s of its own: the window is shot when it must have answered.
  Serve-Once 25000
  & $CapOwn -ProcessId $p.Id -Out (Join-Path $Shots "13-100-manual-check-result.png") -ErrorAction SilentlyContinue
  App-Log $data
}
if (-not $RealFeed) { Verdict ($script:gets -gt 0) "1.0.0 asked the feed ($($script:gets) request(s))" }
Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue

# ---- 3. This build (1.0.1): its automatic check must raise the window on its own.
if ($NewExe -and -not $RealFeed) {
  $data2 = Join-Path $Work "data2"
  Seed $data2 "extension_asked"
  $getsBefore = $script:gets
  $p2 = Start-Sdm $NewExe $data2 "latest-next.json"
  Log "this build started ($($p2.Id)); 30s for its automatic check"
  $auto2 = Wait-UpdatesWin $p2 30
  Verdict $auto2 "this build raises the updates window on its own when a newer release exists"
  Start-Sleep -Seconds 2
  Serve-Once 300
  if ($auto2) {
    & $CapOwn -ProcessId $p2.Id -Out (Join-Path $Shots "14-update-alert-new-sees-103.png")
  } else {
    & $CapOwn -ProcessId $p2.Id -Out (Join-Path $Shots "14-no-auto-window-new.png") -ErrorAction SilentlyContinue
    App-Log $data2
  }
  Verdict ($script:gets -gt $getsBefore) "this build asked the feed"
  Stop-Process -Id $p2.Id -Force -ErrorAction SilentlyContinue

  # ---- 4. The same build in Arabic: the window's own words are Arabic, and its notes are the
  # Arabic section only, laid out right to left (the owner's rule, 2026-12-09).
  $data3 = Join-Path $Work "data3"
  Seed $data3 "extension_asked" "ar"
  $getsBefore = $script:gets
  $p3 = Start-Sdm $NewExe $data3 "latest-next.json"
  Log "this build in Arabic started ($($p3.Id)); 30s for its automatic check"
  $auto3 = Wait-UpdatesWin $p3 30 "التحقق من وجود تحديثات"
  Verdict $auto3 "the Arabic build raises the updates window on its own"
  Start-Sleep -Seconds 2
  Serve-Once 300
  if ($auto3) {
    & $CapOwn -ProcessId $p3.Id -Out (Join-Path $Shots "15-update-alert-new-arabic-rtl.png")
  } else {
    & $CapOwn -ProcessId $p3.Id -Out (Join-Path $Shots "15-no-auto-window-arabic.png") -ErrorAction SilentlyContinue
    App-Log $data3
  }
  Stop-Process -Id $p3.Id -Force -ErrorAction SilentlyContinue
}

if ($null -ne $listener) { $listener.Stop() }
if ($script:bad.Count -gt 0) {
  Log "FAILED VERDICTS: $($script:bad -join ' | ')"
  exit 1
}
Log "DONE"
