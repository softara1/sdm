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
  # The folder picker ("Select the extension directory.") is a plain Windows dialog, not
  # necessarily owned by the same chrome process: search every chrome process's windows.
  $dlg = [IntPtr]::Zero
  for ($i = 0; $i -lt 12 -and $dlg -eq [IntPtr]::Zero; $i++) {
    foreach ($proc in (Get-Process chrome -ErrorAction SilentlyContinue)) {
      foreach ($line in ([GW]::ListWindows($proc.Id) -split '\n')) {
        $parts = $line -split '\|', 2
        if ($parts.Count -eq 2 -and $parts[0] -and $parts[1] -match 'extension directory') {
          $dlg = [IntPtr][int64]$parts[0]
          L ("folder picker: " + $parts[1] + " (" + $parts[0] + ")")
          break
        }
      }
      if ($dlg -ne [IntPtr]::Zero) { break }
    }
    if ($dlg -eq [IntPtr]::Zero) { Start-Sleep 1 }
  }
  if ($dlg -ne [IntPtr]::Zero) {
    $root = [System.Windows.Automation.AutomationElement]::FromHandle($dlg)
    $edits = $root.FindAll([System.Windows.Automation.TreeScope]::Descendants,
      (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty, [System.Windows.Automation.ControlType]::Edit)))
    L ("folder-picker edits: " + $edits.Count)
    foreach ($e in $edits) { try { L ("edit: '" + $e.Current.Name + "' " + $e.Current.BoundingRectangle) } catch {} }
    # The Folder field is a ComboBox here (its edit part is not in the tree): take the
    # bottom-most combo, click into its text part, paste, ENTER.
    $combos = $root.FindAll([System.Windows.Automation.TreeScope]::Descendants,
      (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty, [System.Windows.Automation.ControlType]::ComboBox)))
    L ("folder-picker combos: " + $combos.Count)
    foreach ($c in $combos) { try { L ("combo: '" + $c.Current.Name + "' " + $c.Current.BoundingRectangle) } catch {} }
    $target = $null
    foreach ($c in $combos) { if ($c.Current.Name -match '^Folder') { $target = $c; break } }
    if (-not $target) {
      foreach ($c in $combos) {
        $r = $c.Current.BoundingRectangle
        if ($r.Width -gt 150 -and (-not $target -or $r.Y -gt $target.Current.BoundingRectangle.Y)) { $target = $c }
      }
    }
    if ($target) {
      $r = $target.Current.BoundingRectangle
      Click ([int]($r.X + [Math]::Min(60, $r.Width / 2))) ([int]($r.Y + $r.Height / 2))
      Start-Sleep -Milliseconds 600
      $ws = New-Object -ComObject WScript.Shell
      Set-Clipboard "$W\sdm-chromium"
      $ws.SendKeys("^a")
      Start-Sleep -Milliseconds 200
      $ws.SendKeys("^v")
      Start-Sleep -Milliseconds 400
      $ws.SendKeys("{ENTER}")
      Start-Sleep 3
      L 'folder path pasted into the picker combo and confirmed'
    } else { L 'WARN: no usable combo in the picker' }
  } else { L 'WARN: no folder-picker window found after Load unpacked' }
} else { L 'WARN: no "Load unpacked" control in the UIA tree' }
$ext = try { (Invoke-RestMethod 'http://127.0.0.1:9222/json/list' -TimeoutSec 3 | Where-Object { $_.url -like 'chrome-extension://*' } | Select-Object -First 1).url } catch { $null }
L ("extension target after Load unpacked: " + ($ext ? $ext : 'NONE'))
$ok = Open-ExtensionsTab
Start-Sleep 4
Snap '03-extension-loaded'
Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep 2

L 'done'
