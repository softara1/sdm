param([string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
New-Item -ItemType Directory -Force $Out | Out-Null
function Snap($n){ $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out\$n.png"); $g.Dispose(); $im.Dispose() }
function L($m){ $m | Tee-Object "$Out\log.txt" -Append }

Add-Type @"
using System; using System.Runtime.InteropServices;
public static class GW {
  public delegate bool P(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] public static extern void mouse_event(uint f, uint dx, uint dy, uint d, UIntPtr e);
  [DllImport("user32.dll")] public static extern bool EnumWindows(P f, IntPtr l);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint p);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetWindowText(IntPtr h, System.Text.StringBuilder s, int n);
  public static string ListWindows(uint pid) {
    var r = "";
    EnumWindows((h, l) => {
      uint q; GetWindowThreadProcessId(h, out q);
      if (q == pid && IsWindowVisible(h)) {
        var sb = new System.Text.StringBuilder(256); GetWindowText(h, sb, 256);
        r += h.ToInt64() + "|" + sb + "\n";
      }
      return true;
    }, IntPtr.Zero);
    return r;
  }
}
"@
Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes
function Click([int]$x, [int]$y) {
  [GW]::SetCursorPos($x, $y) | Out-Null
  Start-Sleep -Milliseconds 250
  [GW]::mouse_event(2, 0, 0, 0, [UIntPtr]::Zero)
  [GW]::mouse_event(4, 0, 0, 0, [UIntPtr]::Zero)
  Start-Sleep -Milliseconds 500
}
# A named control's center in a window's UI Automation tree, or $null.
function Control-Center([IntPtr]$hwnd, [string]$name) {
  $root = [System.Windows.Automation.AutomationElement]::FromHandle($hwnd)
  $all = $null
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
function Chrome-Hwnd(){ Get-Process chrome -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowHandle -ne 0 } | Select-Object -First 1 -ExpandProperty MainWindowHandle }

# Every match of a name: the extensions page's label and its toggle share "Developer mode";
# the label is left of the toggle, so pick the RIGHTMOST (or the one with a toggle-ish type).
function Control-Rightmost([IntPtr]$hwnd, [string]$name) {
  $root = [System.Windows.Automation.AutomationElement]::FromHandle($hwnd)
  $all = $root.FindAll([System.Windows.Automation.TreeScope]::Descendants,
    [System.Windows.Automation.Condition]::TrueCondition)
  $best = $null
  foreach ($el in $all) {
    if ($el.Current.Name -eq $name) {
      $r = $el.Current.BoundingRectangle
      if (-not $best -or $r.X -gt $best[0]) { $best = @($r.X, [int]($r.X + $r.Width / 2), [int]($r.Y + $r.Height / 2), $el.Current.ControlType.ProgrammaticName) }
    }
  }
  if ($best) { return @($best[1], $best[2], $best[3]) }
  return $null
}

# Deterministic navigation via the DevTools endpoint: keyboard chords ("^l", "^v")
# leak their letter into the omnibox on this image (a search for "lchrome://...",
# then for "v"), and chrome:// startup URLs fall back to New Tab. Drive the tab by
# wire instead and verify the target's URL before the screenshot.
function Open-ExtensionsTab(){
  $deadline = (Get-Date).AddSeconds(40)
  while ((Get-Date) -lt $deadline) {
    try {
      $list = Invoke-RestMethod 'http://127.0.0.1:9222/json/list' -TimeoutSec 3
      if ($list) {
        Invoke-RestMethod -Method PUT -Uri 'http://127.0.0.1:9222/json/new?chrome%3A%2F%2Fextensions' -TimeoutSec 5 | Out-Null
        Start-Sleep 3
        $list = Invoke-RestMethod 'http://127.0.0.1:9222/json/list' -TimeoutSec 3
        if ($list | Where-Object { $_.url -eq 'chrome://extensions/' }) { return $true }
      }
    } catch { Start-Sleep 2 }
    Start-Sleep 1
  }
  return $false
}

# The guide's zip, extracted as a user would: the folder with manifest.json at its root.
$R = (Resolve-Path 'sdm\target\extension').Path
$W = Join-Path $env:RUNNER_TEMP 'guide'; Remove-Item $W -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory -Force $W | Out-Null
Copy-Item "$R\sdm-chromium.zip" "$W\sdm-chromium.zip" -Force
Expand-Archive "$W\sdm-chromium.zip" "$W\sdm-chromium" -Force
if (-not (Test-Path "$W\sdm-chromium\manifest.json")) { L 'FAIL: no manifest.json at the extracted root'; exit 1 }
$m = Get-Content "$W\sdm-chromium\manifest.json" -Raw | ConvertFrom-Json
L ("zip ok: " + $m.name + " v" + $m.version)

$chrome='C:\Program Files\Google\Chrome\Application\chrome.exe'
L ("Chrome: " + (Get-Item $chrome).VersionInfo.ProductVersion)
function Run($label,$extra=@()){
  Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep 2
  $ud = Join-Path $env:RUNNER_TEMP "gud-$label"; Remove-Item $ud -Recurse -Force -ErrorAction SilentlyContinue
  # chrome:// pages as a startup URL fall back to the New Tab page, and a second invocation
  # doesn't hand one over either (Chrome 158): drive the address bar, as a user types it.
  Start-Process $chrome -ArgumentList (@("--user-data-dir=$ud","--no-first-run","--no-default-browser-check","--remote-debugging-port=9222","--remote-allow-origins=*","--force-renderer-accessibility","--window-position=10,10","--window-size=1000,700") + $extra)
  Start-Sleep 10
  $ok = Open-ExtensionsTab
  L ("extensions tab via devtools for " + $label + ": " + $ok)
  $proc = Get-Process chrome -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowHandle -ne 0 } | Select-Object -First 1
  if ($proc) { (New-Object -ComObject WScript.Shell).AppActivate($proc.Id) | Out-Null }
  Start-Sleep 8
  Snap $label
  Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep 2
  return $ud
}

# 1: the extensions page as the user first sees it (Developer mode off, toggle top right).
Run '01-extensions-page'

# 2+3, one session: Developer mode on by the guide's own click, then Load unpacked and the
# folder picked in the dialog - the shots then prove the guide's steps, not a switch.
$ud = Join-Path $env:RUNNER_TEMP 'gud-02-devmode'
Remove-Item $ud -Recurse -Force -ErrorAction SilentlyContinue
Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep 2
Start-Process $chrome -ArgumentList @("--user-data-dir=$ud","--no-first-run","--no-default-browser-check","--remote-debugging-port=9222","--remote-allow-origins=*","--force-renderer-accessibility","--window-position=10,10","--window-size=1000,700")
Start-Sleep 10
$ok = Open-ExtensionsTab
L ("extensions tab via devtools for 02: " + $ok)
$hw = Chrome-Hwnd
if ($hw) { (New-Object -ComObject WScript.Shell).AppActivate((Get-Process chrome | Where-Object { $_.MainWindowHandle -eq $hw }).Id) | Out-Null }
Start-Sleep 2
$at = if ($hw) { Control-Rightmost $hw "Developer mode" } else { $null }
if ($at) {
  L ("clicking Developer mode at $($at[0]),$($at[1]) ($($at[2]))")
  Click $at[0] $at[1]
  Start-Sleep 2
} else { L 'WARN: no "Developer mode" control in the UIA tree' }
Snap '02-developer-mode-on'

# 3: the extension loaded unpacked: the SDM card on the extensions page.
$at = if ($hw) { Control-Center $hw "Load unpacked" } else { $null }
if (-not $at -and $hw) { Start-Sleep 2; $at = Control-Center $hw "Load unpacked" }
if ($at) {
  L ("clicking Load unpacked at $($at[0]),$($at[1])")
  Click $at[0] $at[1]
  Start-Sleep 4
  # The folder picker is a plain Windows dialog owned by the SAME chrome process: list its
  # windows and take the one that is not the main window.
  $dlg = [IntPtr]::Zero
  $cpid = (Get-Process chrome -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowHandle -eq $hw } | Select-Object -First 1).Id
  if (-not $cpid) { $cpid = (Get-Process chrome -ErrorAction SilentlyContinue | Select-Object -First 1).Id }
  for ($i = 0; $i -lt 12 -and $dlg -eq [IntPtr]::Zero; $i++) {
    $wins = [GW]::ListWindows($cpid)
    L ("chrome windows: " + ($wins -replace '\n', ' ; '))
    foreach ($line in ($wins -split '\n')) {
      $parts = $line -split '\|', 2
      if ($parts.Count -eq 2 -and $parts[0]) {
        $h = [IntPtr][int64]$parts[0]
        if ($h -ne $hw -and $parts[1] -notmatch 'New Tab|Extensions') { $dlg = $h; break }
      }
    }
    if ($dlg -eq [IntPtr]::Zero) { Start-Sleep 1 }
  }
  if ($dlg -ne [IntPtr]::Zero) {
    $root = [System.Windows.Automation.AutomationElement]::FromHandle($dlg)
    $edits = $root.FindAll([System.Windows.Automation.TreeScope]::Descendants,
      (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty, [System.Windows.Automation.ControlType]::Edit)))
    L ("folder-picker edits: " + $edits.Count)
    $set = $false
    foreach ($e in $edits) {
      try {
        $vp = $e.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern)
        $vp.SetValue("$W\sdm-chromium")
        L ("set folder path on edit '" + $e.Current.Name + "'")
        $set = $true
      } catch { L ("edit refused the value: " + $_.Exception.Message) }
    }
    $btns = $root.FindAll([System.Windows.Automation.TreeScope]::Descendants,
      (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty, [System.Windows.Automation.ControlType]::Button)))
    $invoked = $false
    foreach ($b in $btns) {
      if ($b.Current.Name -match 'Select Folder|Select folder') {
        try { $b.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke(); $invoked = $true; L 'invoked Select Folder' } catch { L ("invoke failed: " + $_.Exception.Message) }
      }
    }
    if (-not $invoked) {
      # Fall back to keystrokes in the dialog (a plain edit takes them fine).
      $ws = New-Object -ComObject WScript.Shell
      $ws.AppActivate($cpid) | Out-Null
      Start-Sleep -Milliseconds 600
      if (-not $set) { $ws.SendKeys("$W\sdm-chromium"); Start-Sleep -Milliseconds 400 }
      $ws.SendKeys("{ENTER}")
      L 'fell back to SendKeys + ENTER in the dialog'
    }
    Start-Sleep 6
  } else { L 'WARN: no folder-picker window found after Load unpacked' }
} else { L 'WARN: no "Load unpacked" control in the UIA tree' }
$ext = try { (Invoke-RestMethod 'http://127.0.0.1:9222/json/list' -TimeoutSec 3 | Where-Object { $_.url -like 'chrome-extension://*' } | Select-Object -First 1).url } catch { $null }
L ("extension target after Load unpacked: " + ($ext ? $ext : 'NONE'))
$ok = Open-ExtensionsTab
Start-Sleep 4
Snap '03-extension-loaded'
Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep 2

L 'done'
