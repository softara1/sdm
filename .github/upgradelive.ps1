# The owner's real upgrade test: the PUBLIC 1.0.1 installer, upgraded in place to the signed
# 1.0.2 candidate over an isolated feed (SDM_UPDATE_FEED on 127.0.0.1, never the public one).
# The candidate's SHA256SUMS.txt.sig is by SDM's real release key: nothing of the check is
# bypassed. Proves the install itself completes (the alert check proved only the window), the
# restarted copy is 1.0.2, and a download row plus a setting survive. Filmed the whole way.
#
#   upgradelive.ps1 -OldSetup <SDM-1.0.1-setup.exe> -CandDir <folder with the 3 assets> -Shots <folder>
param(
  [Parameter(Mandatory)][string]$OldSetup,
  [Parameter(Mandatory)][string]$CandDir,
  [Parameter(Mandatory)][string]$Shots,
  [string]$Work = "$env:TEMP\sdm-upgradelive",
  [int]$Port = 8320
)
$ErrorActionPreference = "Stop"
New-Item -ItemType Directory -Force $Shots | Out-Null
if (Test-Path $Work) { Remove-Item -Recurse -Force $Work }
New-Item -ItemType Directory -Force $Work | Out-Null
$CapOwn = Join-Path $PSScriptRoot "..\sdm\tools\lab\cap-own.ps1"
if (-not (Test-Path $CapOwn)) { $CapOwn = Join-Path $PSScriptRoot "cap-own.ps1" }

function Log([string]$m) { Write-Host ("[{0,6:N1}s] {1}" -f ((Get-Date) - $script:t0).TotalSeconds, $m) }
$script:t0 = Get-Date
$script:bad = @()
function Verdict([bool]$ok, [string]$what) {
  if ($ok) { Log "OK: $what" } else { Log "FAILED: $what"; $script:bad += $what }
}

# ---- The camera rolls first: every state below lands in live.mp4.
$stop = Join-Path $Work "stop.flag"
$frames = Join-Path $Shots "frames"
Start-Process pwsh -ArgumentList '-File',(Join-Path $PSScriptRoot "..\sdm\tools\lab\capture-frames.ps1"),'-Out',$frames,'-StopFile',$stop -WindowStyle Hidden

# ---- The isolated feed: the candidate's three files, a small file to download, latest.json.
$feed = Join-Path $Work "feed"
New-Item -ItemType Directory -Force "$feed\files" | Out-Null
$setup = Get-ChildItem $CandDir -Filter 'SDM-*-setup.exe' | Select-Object -First 1
if (-not $setup) { throw "no SDM-*-setup.exe in $CandDir" }
Copy-Item $setup.FullName "$feed\files\"
Copy-Item (Join-Path $CandDir "SHA256SUMS.txt") "$feed\files\"
Copy-Item (Join-Path $CandDir "SHA256SUMS.txt.sig") "$feed\files\"
$rng = New-Object byte[] 262144; (New-Object Random).NextBytes($rng)
[System.IO.File]::WriteAllBytes("$feed\files\sample.bin", $rng)
$base = "http://127.0.0.1:$Port"
$latest = @{
  tag_name = "v1.0.2"
  published_at = "2026-12-09T12:00:00Z"
  html_url = "https://github.com/softara1/sdm/releases/tag/v1.0.2"
  body = "## English`n- The X button hides SDM to the notification area; it keeps running.`n- The what's-new notes come in your interface's language."
  assets = @(
    @{ name = $setup.Name; browser_download_url = "$base/files/$($setup.Name)" },
    @{ name = "SHA256SUMS.txt"; browser_download_url = "$base/files/SHA256SUMS.txt" },
    @{ name = "SHA256SUMS.txt.sig"; browser_download_url = "$base/files/SHA256SUMS.txt.sig" }
  )
}
$latest | ConvertTo-Json -Depth 5 | Set-Content -Encoding utf8 (Join-Path $feed "latest.json")

$listener = New-Object System.Net.HttpListener
$listener.Prefixes.Add("http://+:$Port/")
$listener.Start()
$script:pendingGet = $null
function Serve-Once([int]$ms) {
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
        Log "feed: GET $($c.Request.Url.AbsolutePath) -> 200"
      } else {
        $c.Response.StatusCode = 404
        Log "feed: GET $($c.Request.Url.AbsolutePath) -> 404"
      }
      $c.Response.Close()
    } catch { Log "feed: answering $($c.Request.Url.AbsolutePath) failed: $_" }
  }
}

Add-Type @"
using System; using System.Text; using System.Runtime.InteropServices;
public static class AW {
  public delegate bool P(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] public static extern bool EnumWindows(P f, IntPtr l);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint p);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] public static extern void mouse_event(uint f, uint dx, uint dy, uint d, UIntPtr e);
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int L, T, R, B; }
  public static IntPtr FindTitled(string prefix) {
    IntPtr found = IntPtr.Zero;
    EnumWindows((h, l) => {
      uint q; GetWindowThreadProcessId(h, out q);
      if (IsWindowVisible(h)) {
        var sb = new StringBuilder(512); GetWindowText(h, sb, 512);
        if (sb.ToString().StartsWith(prefix)) { found = h; return false; }
      }
      return true;
    }, IntPtr.Zero);
    return found;
  }
}
"@
Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes

function Click([int]$x, [int]$y) {
  [AW]::SetCursorPos($x, $y) | Out-Null
  Start-Sleep -Milliseconds 250
  [AW]::mouse_event(2, 0, 0, 0, [UIntPtr]::Zero)
  [AW]::mouse_event(4, 0, 0, 0, [UIntPtr]::Zero)
  Start-Sleep -Milliseconds 500
}

# A named control's center, as UI Automation (the app's AccessKit tree) sees it, or $null.
function Control-Center([IntPtr]$hwnd, [string]$name) {
  $root = [System.Windows.Automation.AutomationElement]::FromHandle($hwnd)
  for ($i = 0; $i -lt 10; $i++) {
    $all = $root.FindAll([System.Windows.Automation.TreeScope]::Descendants,
      [System.Windows.Automation.Condition]::TrueCondition)
    if ($all.Count -gt 1) { break }
    Start-Sleep -Milliseconds 300
  }
  foreach ($el in $all) {
    if ($el.Current.Name -eq $name) {
      $r = $el.Current.BoundingRectangle
      return @([int]($r.X + $r.Width / 2), [int]($r.Y + $r.Height / 2))
    }
  }
  return $null
}

# ---- Install the public 1.0.1 silently (per-user, as at home).
Log "installing the public 1.0.1 from $OldSetup"
Start-Process $OldSetup -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',"/LOG=$Work\install-old.log" -Wait
$Exe = @("$env:LOCALAPPDATA\Programs\SDM\sdm.exe", "C:\Program Files\SDM\sdm.exe") |
  Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $Exe) { Get-Content "$Work\install-old.log" -Tail 20; throw "1.0.1 didn't install" }
$oldVer = (Get-Item $Exe).VersionInfo.ProductVersion
Log "installed at $Exe (version $oldVer)"
Verdict ($oldVer -like '1.0.1*') "the public 1.0.1 installed ($oldVer)"

# ---- Its real data folder (%APPDATA%\sdm): first start asks nothing, one setting off its
# default (drop_target false; default true), the update check left on.
$data = Join-Path $env:APPDATA "sdm"
New-Item -ItemType Directory -Force $data | Out-Null
$seed = @{
  language = "en"; language_asked = $true; helpers_asked = $true
  extension_never_ask = $true
  drop_target = $false
  torrent_dht = $false; torrent_lsd = $false; torrent_upnp = $false; torrent_incoming = $false
}
@{ next_id = 1; items = @(); version = 2; settings = $seed } |
  ConvertTo-Json -Depth 5 | Set-Content -Encoding utf8 (Join-Path $data "downloads.json")

function Start-Old([string[]]$extra) {
  $psi = New-Object System.Diagnostics.ProcessStartInfo
  $psi.FileName = $Exe
  $psi.EnvironmentVariables["SDM_UPDATE_FEED"] = "$base/latest.json"
  foreach ($a in $extra) { [void]$psi.ArgumentList.Add($a) }
  $psi.UseShellExecute = $false
  [System.Diagnostics.Process]::Start($psi)
}

# ---- One real download before the upgrade: sample.bin from the feed itself.
$p = Start-Old @('/d', "$base/files/sample.bin", '/n')
Log "1.0.1 started ($($p.Id)), sample.bin asked of it; 40s to finish"
$until = (Get-Date).AddSeconds(40)
$done = $false
while ((Get-Date) -lt $until -and -not $done) {
  Serve-Once 700
  try {
    $j = Get-Content (Join-Path $data "downloads.json") -Raw | ConvertFrom-Json
    if ($j.items.Count -ge 1 -and $j.items[0].downloaded -ge 262144) { $done = $true }
  } catch { }
}
Verdict $done "1.0.1 downloaded sample.bin before the upgrade"

# The completed download's "Download complete" dialog pops over everything and swallows the
# Update now click (the click lands on the dialog: zero feed requests followed). Close it as a
# user would before going on.
$cd = [AW]::FindTitled("Download complete")
for ($i = 0; $i -lt 20 -and $cd -eq [IntPtr]::Zero; $i++) { Start-Sleep -Milliseconds 500; Serve-Once 200; $cd = [AW]::FindTitled("Download complete") }
if ($cd -ne [IntPtr]::Zero) {
  $cc = Control-Center $cd "Close"
  if ($cc) { Click $cc[0] $cc[1]; Log "closed the Download complete dialog" }
  else { [AW]::SetForegroundWindow($cd) | Out-Null; (New-Object -ComObject WScript.Shell).SendKeys("{ESC}"); Log "ESC'd the Download complete dialog" }
  Start-Sleep 1
}
Start-Sleep -Seconds 2; Serve-Once 300
& $CapOwn -ProcessId $p.Id -Out (Join-Path $Shots "20-101-list-before-upgrade.png") -ErrorAction SilentlyContinue

# ---- The updates window (the automatic check finds 1.0.2 in the feed). Update now, clicked.
$uw = $null
$until = (Get-Date).AddSeconds(45)
while ((Get-Date) -lt $until -and -not $uw) {
  Serve-Once 700
  $h = [AW]::FindTitled("Check for updates")
  if ($h -ne [IntPtr]::Zero) { $uw = $h }
}
Verdict ($null -ne $uw) "1.0.1 raised the updates window for 1.0.2"
if (-not $uw) { throw "no updates window; nothing to click" }
& $CapOwn -ProcessId $p.Id -Out (Join-Path $Shots "21-101-update-window.png") -ErrorAction SilentlyContinue
[AW]::SetForegroundWindow($uw) | Out-Null
$at = Control-Center $uw "Update now"
if (-not $at) { $at = Control-Center $uw "Update Now" }
if (-not $at) { throw "no 'Update now' control in the updates window" }
Log "clicking Update now at $($at[0]),$($at[1])"
Click $at[0] $at[1]

# ---- The upgrade: download (17 MB off the feed), the signed sums checked, the installer
# (/VERYSILENT /relaunch=1) over the copy, the new 1.0.2 up by itself. 4 minutes all told.
$ok102 = $false
$until = (Get-Date).AddSeconds(240)
$nextShot = (Get-Date).AddSeconds(30)
$shotIx = 22
while ((Get-Date) -lt $until -and -not $ok102) {
  Serve-Once 800
  $h = [AW]::FindTitled("Sudan Download Manager 1.0.2")
  if ($h -ne [IntPtr]::Zero) { $ok102 = $true }
  if ((Get-Date) -ge $nextShot -and -not $ok102) {
    # The update window every 30s: progress, or the failure text it shows.
    if ($p -and -not $p.HasExited) { & $CapOwn -ProcessId $p.Id -Out (Join-Path $Shots ("{0}-update-wait.png" -f $shotIx)) -ErrorAction SilentlyContinue }
    $script:shotIx += 1
    $nextShot = (Get-Date).AddSeconds(30)
  }
}
if (-not $ok102 -and $p -and -not $p.HasExited) { & $CapOwn -ProcessId $p.Id -Out (Join-Path $Shots "29-update-timeout.png") -ErrorAction SilentlyContinue }
Verdict $ok102 "the main window came back as 1.0.2 after Update now"
if ($ok102) {
  Start-Sleep -Seconds 3; Serve-Once 300
  $p2 = Get-Process sdm -ErrorAction SilentlyContinue | Select-Object -First 1
  if ($p2) { & $CapOwn -ProcessId $p2.Id -Out (Join-Path $Shots "30-after-upgrade-102.png") -ErrorAction SilentlyContinue }
}
$newVer = (Get-Item $Exe).VersionInfo.ProductVersion
Verdict ($newVer -like '1.0.2*') "the installed sdm.exe is 1.0.2 ($newVer)"

# ---- What survived: the sample.bin row and the drop_target=false setting.
try {
  $j = Get-Content (Join-Path $data "downloads.json") -Raw | ConvertFrom-Json
  Verdict ($j.items.Count -ge 1 -and $j.items[0].file_name -match 'sample') "the download row survived the upgrade ($($j.items.Count) row(s))"
  Verdict ($j.settings.drop_target -eq $false) "the changed setting survived the upgrade (drop_target=$($j.settings.drop_target))"
} catch { Verdict $false "downloads.json unreadable after the upgrade: $_" }

# ---- Wrap: the video, the log, the verdicts.
New-Item $stop -ItemType File -Force | Out-Null
Start-Sleep -Seconds 3
Copy-Item (Join-Path $data "logs\sdm.log") (Join-Path $Shots "sdm-after.log") -ErrorAction SilentlyContinue
Get-ChildItem $Shots | Select-Object Name,Length | ForEach-Object { Log "shot: $($_.Name) $($_.Length)" }
if ($script:bad.Count) { Log "FAILURES: $($script:bad -join '; ')"; exit 1 }
Log "all checks passed"
