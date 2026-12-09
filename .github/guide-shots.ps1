param([string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
New-Item -ItemType Directory -Force $Out | Out-Null
function Snap($n){ $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out\$n.png"); $g.Dispose(); $im.Dispose() }
function L($m){ $m | Tee-Object "$Out\log.txt" -Append }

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
  Start-Process $chrome -ArgumentList (@("--user-data-dir=$ud","--no-first-run","--no-default-browser-check","--window-position=60,60","--window-size=1200,800") + $extra)
  Start-Sleep 15
  $proc = Get-Process chrome -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowHandle -ne 0 } | Select-Object -First 1
  if ($proc) {
    $ws = New-Object -ComObject WScript.Shell
    $ws.AppActivate($proc.Id) | Out-Null
    Start-Sleep -Milliseconds 1200
    # Paste, not type: a fast "^l" + text leaks the l into the address bar (a search for
    # "lchrome://extensions" was the result).
    Set-Clipboard "chrome://extensions"
    $ws.SendKeys("^l")
    Start-Sleep -Milliseconds 1000
    $ws.SendKeys("^v")
    Start-Sleep -Milliseconds 500
    $ws.SendKeys("{ENTER}")
  }
  Start-Sleep 15
  Snap $label
  Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep 2
  return $ud
}

# 1: the extensions page as the user first sees it (Developer mode off, toggle top right).
Run '01-extensions-page'

# 2: Developer mode on - the Load unpacked button shows. Seeded in Preferences (the same
# state the toggle sets), so the page opens exactly as after the user's click.
$ud = Join-Path $env:RUNNER_TEMP 'gud-02-devmode'
New-Item -ItemType Directory -Force "$ud\Default" | Out-Null
'{"extensions":{"ui":{"developer_mode":true}}}' | Set-Content "$ud\Default\Preferences" -Encoding ascii
Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep 2
Start-Process $chrome -ArgumentList @("--user-data-dir=$ud","--no-first-run","--no-default-browser-check","--window-position=60,60","--window-size=1200,800")
Start-Sleep 15
$proc = Get-Process chrome -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowHandle -ne 0 } | Select-Object -First 1
if ($proc) {
  $ws = New-Object -ComObject WScript.Shell
  $ws.AppActivate($proc.Id) | Out-Null
  Start-Sleep -Milliseconds 1200
  Set-Clipboard "chrome://extensions"
  $ws.SendKeys("^l")
  Start-Sleep -Milliseconds 1000
  $ws.SendKeys("^v")
  Start-Sleep -Milliseconds 500
  $ws.SendKeys("{ENTER}")
}
Start-Sleep 15
Snap '02-developer-mode-on'
Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep 2

# 3: the extension loaded unpacked: the SDM card on the extensions page.
Run '03-extension-loaded' @('--disable-features=DisableLoadExtensionCommandLineSwitch',"--load-extension=$W\sdm-chromium")

L 'done'
