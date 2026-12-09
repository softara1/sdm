# The owner's browser-button proof against the real installed SDM on a live desktop
# (workflow 77-release-readiness). Each button in the "Add SDM to your browser" window is
# clicked for real, and what happens next is captured: the browser that opens, the address
# it lands on (read from its address bar, not assumed), the install prompt, the installed
# state, and SDM's own "Connected" once the extension reaches it. A screenshot per step, a
# verdict per browser; any failed verdict fails the run.
#
#   offer-live.ps1 -Exe "C:\...\SDM\sdm.exe" -Shots <folder>
param(
  [Parameter(Mandatory)][string]$Exe,
  [Parameter(Mandatory)][string]$Shots,
  [string]$Work = "$env:TEMP\sdm-offer-live"
)
$ErrorActionPreference = "Stop"
New-Item -ItemType Directory -Force $Shots | Out-Null
if (Test-Path $Work) { Remove-Item -Recurse -Force $Work }
New-Item -ItemType Directory -Force $Work | Out-Null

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
  [DllImport("user32.dll")] public static extern IntPtr SendMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int L, T, R, B; }
  // Every visible top-level window: "handle|pid|title|L,T,R,B" per line.
  public static string All() {
    var lines = new List<string>();
    EnumWindows((h, l) => {
      if (IsWindowVisible(h)) {
        var sb = new StringBuilder(512); GetWindowText(h, sb, 512);
        if (sb.Length > 0) {
          uint p; GetWindowThreadProcessId(h, out p);
          RECT r; GetWindowRect(h, out r);
          lines.Add(h.ToInt64() + "|" + p + "|" + sb.ToString().Replace("|", "/") + "|" + r.L + "," + r.T + "," + r.R + "," + r.B);
        }
      }
      return true;
    }, IntPtr.Zero);
    return string.Join("\n", lines);
  }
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
}
"@
Add-Type -AssemblyName System.Windows.Forms,System.Drawing

function Log([string]$m) { Write-Host ("[{0,6:N1}s] {1}" -f ((Get-Date) - $script:t0).TotalSeconds, $m) }
$script:t0 = Get-Date
$script:bad = @()
function Verdict([bool]$ok, [string]$what) {
  if ($ok) { Log "OK: $what" } else { Log "FAILED: $what"; $script:bad += $what }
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
  [LW]::SetCursorPos($x, $y) | Out-Null
  Start-Sleep -Milliseconds 250
  [LW]::mouse_event(2, 0, 0, 0, [UIntPtr]::Zero)
  [LW]::mouse_event(4, 0, 0, 0, [UIntPtr]::Zero)
  Start-Sleep -Milliseconds 500
}

# A visible window of one of the named processes whose title matches; "handle|pid|title|rect".
function Wait-BrowserWin([string[]]$procs, [string]$titleMatch, [int]$secs) {
  $until = (Get-Date).AddSeconds($secs)
  while ((Get-Date) -lt $until) {
    foreach ($line in ([LW]::All() -split "`n")) {
      $parts = $line -split "\|", 4
      if ($parts.Count -lt 4) { continue }
      $pname = (Get-Process -Id ([int]$parts[1]) -ErrorAction SilentlyContinue).ProcessName
      if ($pname -and ($procs -contains $pname.ToLower()) -and $parts[2] -match $titleMatch) {
        return $line
      }
    }
    Start-Sleep -Milliseconds 700
  }
  $titles = ([LW]::All() -split "`n") | ForEach-Object { ($_ -split "\|", 4)[2] }
  Log "no window of $($procs -join '/') matching '$titleMatch' in ${secs}s; windows: $($titles -join ' ;; ')"
  return $null
}

# Their windows are asked to close (WM_CLOSE), so the browser writes its state and exits.
function Close-WinsGently([string[]]$procs) {
  foreach ($line in ([LW]::All() -split "`n")) {
    $parts = $line -split "\|", 4
    if ($parts.Count -lt 4) { continue }
    $pname = (Get-Process -Id ([int]$parts[1]) -ErrorAction SilentlyContinue).ProcessName
    if ($pname -and ($procs -contains $pname.ToLower())) {
      [LW]::SendMessage([IntPtr]([long]$parts[0]), 0x10, [IntPtr]::Zero, [IntPtr]::Zero) | Out-Null
    }
  }
}

# Browsers are killed; Explorer folder windows are closed (their process is the shell).
function Close-Wins([string[]]$procs, [string]$titleMatch) {
  foreach ($line in ([LW]::All() -split "`n")) {
    $parts = $line -split "\|", 4
    if ($parts.Count -lt 4) { continue }
    $pname = (Get-Process -Id ([int]$parts[1]) -ErrorAction SilentlyContinue).ProcessName
    if ($pname -and ($procs -contains $pname.ToLower()) -and $parts[2] -match $titleMatch) {
      if ($pname -eq "explorer") {
        [LW]::SendMessage([IntPtr]([long]$parts[0]), 0x10, [IntPtr]::Zero, [IntPtr]::Zero) | Out-Null
      } else {
        Stop-Process -Id ([int]$parts[1]) -Force -ErrorAction SilentlyContinue
      }
    }
  }
}

# The offer window of $procId: its handle and rect.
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

# A button named $name in any window of the named processes, via UI Automation; clicked. True
# when found (and clicked), false when it never showed.
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
function UIA-Click([string[]]$procs, [string]$name, [int]$secs) {
  $until = (Get-Date).AddSeconds($secs)
  while ((Get-Date) -lt $until) {
    $pids = Get-Process -ErrorAction SilentlyContinue | Where-Object { $procs -contains $_.ProcessName.ToLower() } | ForEach-Object { $_.Id }
    foreach ($procId in $pids) {
      $cond = New-Object System.Windows.Automation.AndCondition(
        (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty, [System.Windows.Automation.ControlType]::Button)),
        (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty, $name)),
        (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ProcessIdProperty, [int]$procId)))
      $el = [System.Windows.Automation.AutomationElement]::RootElement.FindFirst([System.Windows.Automation.TreeScope]::Descendants, $cond)
      if ($el) {
        try {
          $invoke = $el.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern)
          $invoke.Invoke()
          Log "UIA: clicked '$name'"
          return $true
        } catch {
          $b = $el.Current.BoundingRectangle
          Click ([int]($b.X + $b.Width / 2)) ([int]($b.Y + $b.Height / 2))
          Log "UIA: clicked '$name' at its rectangle"
          return $true
        }
      }
    }
    Start-Sleep -Milliseconds 900
  }
  return $false
}

# The text of the address bar of a Chromium browser (the page it is on, read, not assumed).
function UIA-Address([string[]]$procs, [int]$secs) {
  $until = (Get-Date).AddSeconds($secs)
  while ((Get-Date) -lt $until) {
    $pids = Get-Process -ErrorAction SilentlyContinue | Where-Object { $procs -contains $_.ProcessName.ToLower() } | ForEach-Object { $_.Id }
    foreach ($procId in $pids) {
      $cond = New-Object System.Windows.Automation.AndCondition(
        (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty, [System.Windows.Automation.ControlType]::Edit)),
        (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ProcessIdProperty, [int]$procId)))
      $el = [System.Windows.Automation.AutomationElement]::RootElement.FindFirst([System.Windows.Automation.TreeScope]::Descendants, $cond)
      if ($el) {
        try {
          $v = $el.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern)
          if ($v.Current.Value -match '^(https?|chrome|edge|about):') { return $v.Current.Value }
        } catch {}
      }
    }
    Start-Sleep -Milliseconds 900
  }
  return ""
}

# The window's tabs, logged; the one matching $nameMatch is selected. True when it was there.
function UIA-ActivateTab([string[]]$procs, [string]$nameMatch) {
  $pids = Get-Process -ErrorAction SilentlyContinue | Where-Object { $procs -contains $_.ProcessName.ToLower() } | ForEach-Object { $_.Id }
  foreach ($procId in $pids) {
    $cond = New-Object System.Windows.Automation.AndCondition(
      (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty, [System.Windows.Automation.ControlType]::TabItem)),
      (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ProcessIdProperty, [int]$procId)))
    $els = [System.Windows.Automation.AutomationElement]::RootElement.FindAll([System.Windows.Automation.TreeScope]::Descendants, $cond)
    foreach ($el in $els) {
      Log "$($procs -join '/') tab: $($el.Current.Name)"
      if ($el.Current.Name -match $nameMatch) {
        try {
          $sel = $el.GetCurrentPattern([System.Windows.Automation.SelectionItemPattern]::Pattern)
          $sel.Select()
          return $true
        } catch {
          $b = $el.Current.BoundingRectangle
          Click ([int]($b.X + $b.Width / 2)) ([int]($b.Y + $b.Height / 2))
          return $true
        }
      }
    }
  }
  return $false
}

# A data folder whose first start asks nothing and checks nothing, with the offer due.
$data = Join-Path $Work "data"
New-Item -ItemType Directory -Force $data | Out-Null
@{
  next_id = 1; items = @(); version = 2
  settings = @{
    language = "en"; language_asked = $true; helpers_asked = $true
    update_check = $false; drop_target = $false
    torrent_dht = $false; torrent_lsd = $false; torrent_upnp = $false; torrent_incoming = $false
  }
} | ConvertTo-Json -Depth 5 | Set-Content -Encoding utf8 (Join-Path $data "downloads.json")

# The browsers' first-run screens are settled before the app's own clicks open them. Edge's
# "Make Microsoft Edge your own" is silenced by policy (this image shows it even after a
# --no-first-run prime), and each browser is opened once quiet so a later open goes straight
# to the page it was given.
foreach ($root in @("HKLM:\SOFTWARE\Policies\Microsoft\Edge", "HKCU:\SOFTWARE\Policies\Microsoft\Edge")) {
  try {
    New-Item -Path $root -Force | Out-Null
    New-ItemProperty -Path $root -Name "HideFirstRunExperience" -PropertyType DWord -Value 1 -Force | Out-Null
  } catch { }
}
# Chrome's own "we ran before" note, written up front: a --no-first-run prime never writes it,
# so the app's plain later start would still be Chrome's welcome tour and the page it was
# given is dropped.
# Nor its "What's New" page: with the sentinel in place a fresh profile reads as an upgrade,
# and Chrome would open chrome://whats-new instead of the page the app gave it.
foreach ($root in @("HKLM:\SOFTWARE\Policies\Google\Chrome", "HKCU:\SOFTWARE\Policies\Google\Chrome")) {
  try {
    New-Item -Path $root -Force | Out-Null
    New-ItemProperty -Path $root -Name "PromotionalTabsEnabled" -PropertyType DWord -Value 0 -Force | Out-Null
  } catch { }
}
$chromeUserData = Join-Path $env:LOCALAPPDATA "Google\Chrome\User Data"
New-Item -ItemType Directory -Force $chromeUserData | Out-Null
try {
  $chromeExe = (Get-Command chrome -ErrorAction Stop).Source
  Log "Chrome: $((Get-Item $chromeExe).VersionInfo.ProductVersion) at $chromeExe"
} catch { Log "chrome not on PATH" }
foreach ($pol in @("HKLM:\SOFTWARE\Policies\Google\Chrome", "HKCU:\SOFTWARE\Policies\Google\Chrome")) {
  $vals = Get-ItemProperty $pol -ErrorAction SilentlyContinue
  if ($vals) { Log "policies at ${pol}: $(($vals.PSObject.Properties | Where-Object { $_.Name -notmatch '^PS' } | ForEach-Object { "$($_.Name)=$($_.Value)" }) -join ', ')" }
}
foreach ($ip in @("C:\Program Files\Google\Chrome\Application\initial_preferences", "C:\Program Files\Google\Chrome\Application\master_preferences", "C:\Program Files (x86)\Google\Chrome\Application\initial_preferences")) {
  if (Test-Path $ip) {
    Log "initial preferences exist: $ip"
    Log "initial preferences: $((Get-Content $ip -Raw) -replace '\s+', ' ')"
  }
}
Start-Process "msedge" "--no-first-run --no-default-browser-check about:blank" -ErrorAction SilentlyContinue
# Chrome's prime is a REAL first run: no flags, no forged sentinel. Only a Chrome that has
# truly run once takes the page a later start is given.
Start-Process "chrome" "about:blank" -ErrorAction SilentlyContinue
Start-Sleep -Seconds 10
# Closed gently so their state is written, then whatever lingers in the background is stopped:
# a half-alive primed browser takes the page the app later opens and shows a New Tab instead.
Close-WinsGently @("msedge", "chrome")
$waitUntil = (Get-Date).AddSeconds(25)
while ((Get-Date) -lt $waitUntil -and (Get-Process msedge, chrome -ErrorAction SilentlyContinue)) { Start-Sleep -Seconds 1 }
$left = Get-Process msedge, chrome -ErrorAction SilentlyContinue
if ($left) {
  Log "stopping leftover browsers: $(($left | ForEach-Object ProcessName) -join ',')"
  $left | Stop-Process -Force -ErrorAction SilentlyContinue
  Start-Sleep -Seconds 2
}
# A stopped Chrome would otherwise greet the app's launch with "Restore pages?" and park the
# page it was given behind a New Tab: its profile is told the last exit was clean.
$pref = Join-Path $chromeUserData "Default\Preferences"
if (Test-Path $pref) {
  try {
    $j = Get-Content $pref -Raw | ConvertFrom-Json
    $j.profile.exit_type = "Normal"
    ($j | ConvertTo-Json -Depth 100 -Compress) | Set-Content -Encoding utf8 $pref
    Log "Chrome's profile told the last exit was clean"
  } catch { Log "Chrome's Preferences not patched: $_" }
}

$p = $null
$psi = New-Object System.Diagnostics.ProcessStartInfo
$psi.FileName = $Exe
$psi.EnvironmentVariables["SDM_DATA_DIR"] = $data
$psi.UseShellExecute = $false
$p = [System.Diagnostics.Process]::Start($psi)
Log "SDM started ($($p.Id))"
$offer = Wait-Win $p.Id "Add SDM to your browser"
$r = $offer[1]
Snap "20-offer-before-clicks"

# The buttons, measured on this build's fixed window (520 px wide): centered at W-94, the
# three rows 146 / 171 / 204 px below the window's top (Chrome, Edge, Firefox).
$bx = $r.L + 426
$cy = $r.T + 146
$ey = $r.T + 171
$fy = $r.T + 204

# ---- (a) Edge: "Add the extension" must open Edge on SDM's Edge Add-ons page.
[LW]::SetForegroundWindow($offer[0]) | Out-Null
Click $bx $ey
Log "clicked Edge's Add the extension"
$edgeWin = Wait-BrowserWin @("msedge") "SDM|Sudan|Addons" 90
$edgeTitle = if ($edgeWin) { ($edgeWin -split '\|',4)[2] } else { "none" }
Verdict ($null -ne $edgeWin) "Edge opens on SDM's Edge Add-ons page (window title: $edgeTitle)"
$addr = UIA-Address @("msedge") 30
Log "Edge address bar: $addr"
Verdict ($addr -match 'microsoftedge\.microsoft\.com/addons/detail/.*bgpdkmlkdlafombhkbgdghfaonaalaio') "Edge's address bar shows the store page ($addr)"
Snap "21-edge-store-page"
$got = UIA-Click @("msedge") "Get" 40
Verdict $got "the store page's Get button is there and was clicked"
Start-Sleep -Seconds 3
Snap "22-edge-get-prompt"
$added = UIA-Click @("msedge") "Add extension" 25
Verdict $added "Edge's install prompt shows and its Add extension was clicked"
Start-Sleep -Seconds 8
Snap "23-edge-after-add"
# The extension reaches SDM through the native host; the data folder notes it.
$seenFile = Join-Path $data "extension-seen"
$seen = $false
$until = (Get-Date).AddSeconds(60)
while ((Get-Date) -lt $until) {
  if ((Test-Path $seenFile) -and ((Get-Content $seenFile -Raw) -match "Edge")) { $seen = $true; break }
  Start-Sleep -Seconds 2
}
Verdict $seen "SDM heard from Edge's extension (extension-seen lists it)"
Close-Wins @("msedge") "."
Start-Sleep -Seconds 2
[LW]::SetForegroundWindow($offer[0]) | Out-Null
Start-Sleep -Seconds 2
Snap "24-offer-edge-connected"

# ---- (b) Chrome: "Show me how" opens the extension's folder, the three steps, and
# chrome://extensions in Chrome.
[LW]::SetForegroundWindow($offer[0]) | Out-Null
Click $bx $cy
Log "clicked Chrome's Show me how"
$chromeWin = Wait-BrowserWin @("chrome") "Extensions" 60
$caddr = UIA-Address @("chrome") 20
if ((-not $chromeWin) -or ($caddr -notmatch '^chrome://extensions')) {
  # Chrome can put its own New Tab in front and the page the app gave behind it: the window's
  # tabs are listed, and an Extensions one is brought to the front before giving up.
  if (UIA-ActivateTab @("chrome") "Extensions") {
    Start-Sleep -Seconds 2
    if (-not $chromeWin) { $chromeWin = Wait-BrowserWin @("chrome") "Extensions" 15 }
    $caddr = UIA-Address @("chrome") 15
    Log "after switching to the Extensions tab, the address bar: $caddr"
  }
}
$chromeTitle = if ($chromeWin) { ($chromeWin -split '\|',4)[2] } else { "none" }
Verdict ($null -ne $chromeWin) "Chrome opens on chrome://extensions (window title: $chromeTitle)"
Log "Chrome address bar: $caddr"
Verdict ($caddr -match '^chrome://extensions') "Chrome's address bar shows chrome://extensions ($caddr)"
$chromeCmd = (Get-CimInstance Win32_Process -Filter "Name='chrome.exe'" -ErrorAction SilentlyContinue | Where-Object { $_.CommandLine -match 'chrome://extensions' } | Select-Object -First 1).CommandLine
Verdict ($null -ne $chromeCmd) "Chrome was started with chrome://extensions (its own command line carries it)"
if (-not $chromeWin) {
  # Every free way of opening that page, then a clean official Chrome, before anything is
  # called impossible. Each variant starts from a stopped Chrome with a clean-exit profile.
  function Reset-Chrome() {
    Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
    Start-Sleep -Seconds 3
    $pf = Join-Path $chromeUserData "Default\Preferences"
    if (Test-Path $pf) {
      try {
        $jj = Get-Content $pf -Raw | ConvertFrom-Json
        $jj.profile.exit_type = "Normal"
        ($jj | ConvertTo-Json -Depth 100 -Compress) | Set-Content -Encoding utf8 $pf
      } catch { }
    }
  }
  function Try-Launch([string]$how, [scriptblock]$launch) {
    Reset-Chrome
    & $launch
    $w = Wait-BrowserWin @("chrome") "Extensions" 25
    Verdict ($null -ne $w) ("experiment: {0} (window title: {1})" -f $how, $(if ($w) { ($w -split '\|',4)[2] } else { 'none' }))
    return $w
  }
  Try-Launch "by hand: chrome chrome://extensions" { Start-Process "chrome" "chrome://extensions" -ErrorAction SilentlyContinue } | Out-Null
  Try-Launch "by hand: chrome --new-window chrome://extensions" { Start-Process "chrome" "--new-window","chrome://extensions" -ErrorAction SilentlyContinue } | Out-Null
  Try-Launch "by hand: cmd start chrome chrome://extensions" { & cmd /c 'start "" chrome chrome://extensions' } | Out-Null
  $def = (Get-ItemProperty "HKCU:\Software\Microsoft\Windows\Shell\Associations\UrlAssociations\https\UserChoice" -ErrorAction SilentlyContinue).ProgId
  Log "default https handler: $def"
  Try-Launch "by hand: the shell's URL handler (rundll32)" { Start-Process "rundll32" "url.dll,FileProtocolHandler chrome://extensions" -ErrorAction SilentlyContinue } | Out-Null
  # The control: an ordinary https page on the same command line. Chrome has dropped chrome://
  # command-line URLs since Chrome 84 (mozilla/web-ext#1979); if this one opens, the machine is
  # innocent and the scheme is the culprit.
  Reset-Chrome
  Start-Process "chrome" "https://example.com" -ErrorAction SilentlyContinue
  $w = Wait-BrowserWin @("chrome") "Example" 25
  Verdict ($null -ne $w) ("control: chrome https://example.com opens (window title: {0})" -f $(if ($w) { ($w -split '\|',4)[2] } else { 'none' }))
  # A clean official Chrome (Chrome for Testing), its own profile, its own first run done.
  $clean = $null
  try {
    $cftJson = Invoke-RestMethod "https://googlechromelabs.github.io/chrome-for-testing/last-known-good-versions-with-downloads.json" -TimeoutSec 30
    $cftUrl = ($cftJson.channels.Stable.downloads.chrome | Where-Object { $_.platform -eq "win64" }).url
    Log "Chrome for Testing: $cftUrl"
    $zip = Join-Path $Work "cft.zip"
    & curl.exe -sL --max-time 300 $cftUrl -o $zip
    $cftDir = Join-Path $Work "cft"
    New-Item -ItemType Directory -Force $cftDir | Out-Null
    & tar.exe -xf $zip --strip-components=1 -C $cftDir
    $cftExe = Join-Path $cftDir "chrome.exe"
    $cftData = Join-Path $Work "cft-profile"
    Log "clean Chrome: $((Get-Item $cftExe).VersionInfo.ProductVersion) at $cftExe"
    # chrome.exe's main process stays alive until every window closes; launch it detached
    # (calling it directly with & blocks the script forever and the step hangs).
    Start-Process $cftExe -ArgumentList "--user-data-dir=$cftData","about:blank" -ErrorAction SilentlyContinue | Out-Null
    Start-Sleep -Seconds 10
    Close-WinsGently @("chrome")
    $w3 = (Get-Date).AddSeconds(20)
    while ((Get-Date) -lt $w3 -and (Get-Process chrome -ErrorAction SilentlyContinue)) { Start-Sleep -Seconds 1 }
    Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
    Start-Sleep -Seconds 2
    $clean = Try-Launch "clean Chrome for Testing opens chrome://extensions" { Start-Process $cftExe "--user-data-dir=$cftData","chrome://extensions" -ErrorAction SilentlyContinue }
  } catch { Log "Chrome for Testing couldn't be tried: $_" }
  if ($clean) {
    # The button itself, against the clean Chrome: Windows' "Google Chrome" now names it, and
    # a fresh SDM (its offer lists the browsers when it is made) clicks again.
    try {
      $sme = "HKLM:\SOFTWARE\Clients\StartMenuInternet\Google Chrome\shell\open\command"
      $oldCmd = (Get-ItemProperty $sme).'(default)'
      Log "Google Chrome's open command was: $oldCmd"
      Set-ItemProperty $sme -Name "(default)" -Value "`"$cftExe`" --single-argument %1"
      $psiX = New-Object System.Diagnostics.ProcessStartInfo
      $psiX.FileName = $Exe; $psiX.Arguments = "/exit"
      $psiX.EnvironmentVariables["SDM_DATA_DIR"] = $data
      $psiX.UseShellExecute = $false
      [System.Diagnostics.Process]::Start($psiX) | Out-Null
      Start-Sleep -Seconds 3
      Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
      Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
      Start-Sleep -Seconds 2
      $data3 = Join-Path $Work "data3"
      New-Item -ItemType Directory -Force $data3 | Out-Null
      @{
        next_id = 1; items = @(); version = 2
        settings = @{
          language = "en"; language_asked = $true; helpers_asked = $true
          update_check = $false; drop_target = $false
          torrent_dht = $false; torrent_lsd = $false; torrent_upnp = $false; torrent_incoming = $false
        }
      } | ConvertTo-Json -Depth 5 | Set-Content -Encoding utf8 (Join-Path $data3 "downloads.json")
      $psi3 = New-Object System.Diagnostics.ProcessStartInfo
      $psi3.FileName = $Exe
      $psi3.EnvironmentVariables["SDM_DATA_DIR"] = $data3
      $psi3.UseShellExecute = $false
      $p = [System.Diagnostics.Process]::Start($psi3)
      Log "SDM restarted ($($p.Id)) with the clean Chrome as Google Chrome"
      $offer3 = Wait-Win $p.Id "Add SDM to your browser"
      $r3 = $offer3[1]
      [LW]::SetForegroundWindow($offer3[0]) | Out-Null
      Click ($r3.L + 426) ($r3.T + 146)
      Log "clicked Chrome's Show me how, against the clean Chrome"
      $w4 = Wait-BrowserWin @("chrome") "Extensions" 45
      Verdict ($null -ne $w4) "the button opens chrome://extensions in a clean Chrome (window title: $(if ($w4) { ($w4 -split '\|',4)[2] } else { 'none' }))"
      $caddr4 = UIA-Address @("chrome") 20
      Log "clean Chrome address bar: $caddr4"
      Verdict ($caddr4 -match '^chrome://extensions') "clean Chrome's address bar shows chrome://extensions ($caddr4)"
    } catch { Log "the clean-Chrome re-click couldn't run: $_" }
  }
}
$folderWin = Wait-BrowserWin @("explorer") "chromium" 30
Verdict ($null -ne $folderWin) "Explorer opens the extension's chromium folder"
$stepsWin = Wait-BrowserWin @("notepad") "STEPS" 30
Verdict ($null -ne $stepsWin) "the three steps open (STEPS-en.txt)"
Snap "25-chrome-show-me-how"
Close-Wins @("chrome") "."
Close-Wins @("notepad") "STEPS"
Close-Wins @("explorer") "chromium"
Start-Sleep -Seconds 2

# ---- (c) Firefox: "Show me how" opens the extension's folder, the steps, and
# about:debugging in Firefox. The offer's handle and spot can be stale after the browser
# experiments, and a buried window swallows the click: re-find it and retry until a
# Firefox, Explorer or Notepad window proves the click landed.
# No leftovers may cover the offer: a Chrome-for-Testing window mid "Restore pages?" can sit
# on the button and swallow the click (the 1e8f9cb run).
Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
Close-Wins @("notepad") "STEPS"
Close-Wins @("explorer") "."
Start-Sleep -Seconds 3
$landed = $false
foreach ($try in 1..3) {
  $before = ([LW]::All() -split "`n")
  $offerNow = Wait-Win $p.Id "Add SDM to your browser"
  $rn = $offerNow[1]
  [LW]::SetForegroundWindow($offerNow[0]) | Out-Null
  Start-Sleep -Milliseconds 500
  Click ($rn.L + 426) ($rn.T + 204)
  $wait4 = (Get-Date).AddSeconds(10)
  while ((Get-Date) -lt $wait4 -and -not $landed) {
    Start-Sleep -Milliseconds 700
    foreach ($line in ([LW]::All() -split "`n")) {
      if ($before -contains $line) { continue }
      $parts = $line -split "\|", 4
      if ($parts.Count -lt 4) { continue }
      $pname = (Get-Process -Id ([int]$parts[1]) -ErrorAction SilentlyContinue).ProcessName
      if ($pname -and (@('firefox','explorer','notepad') -contains $pname.ToLower())) { $landed = $true; break }
    }
  }
  if ($landed) { break }
  Log "the Firefox click didn't land; trying again"
}
Log "clicked Firefox's Show me how"
$ffWin = Wait-BrowserWin @("firefox") "Debugging" 90
$ffTitle = if ($ffWin) { ($ffWin -split '\|',4)[2] } else { "none" }
Verdict ($null -ne $ffWin) "Firefox opens on about:debugging (window title: $ffTitle)"
$ffAddr = UIA-Address @("firefox") 30
Log "Firefox address bar: $ffAddr"
Snap "26-firefox-show-me-how"
$folderWin2 = Wait-BrowserWin @("explorer") "extension" 20
Verdict ($null -ne $folderWin2) "Explorer opens the extension's folder"
Verdict ($null -ne (Wait-BrowserWin @("notepad") "STEPS" 10)) "the three steps open again"
Close-Wins @("firefox") "."
Close-Wins @("notepad") "STEPS"
Close-Wins @("explorer") "extension"

# Done with the app.
$psi2 = New-Object System.Diagnostics.ProcessStartInfo
$psi2.FileName = $Exe; $psi2.Arguments = "/exit"
$psi2.EnvironmentVariables["SDM_DATA_DIR"] = $data
$psi2.UseShellExecute = $false
[System.Diagnostics.Process]::Start($psi2) | Out-Null
Start-Sleep -Seconds 3
Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue

if ($script:bad.Count -gt 0) {
  Log "FAILED VERDICTS: $($script:bad -join ' | ')"
  exit 1
}
Log "ALL BROWSER-BUTTON CHECKS PASSED"
