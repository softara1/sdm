param([string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
New-Item -ItemType Directory -Force $Out | Out-Null
function Full($n){ $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out/$n.png"); $g.Dispose(); $im.Dispose() }
$chrome = (Get-Command chrome -ErrorAction SilentlyContinue).Source
if (-not $chrome) { $chrome = 'C:\Program Files\Google\Chrome\Application\chrome.exe' }
"chrome=$chrome version=$((Get-Item $chrome).VersionInfo.ProductVersion)" | Out-File "$Out\info.txt"
$ud = Join-Path $env:RUNNER_TEMP 'ar-profile'; Remove-Item $ud -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force "$ud\Default" | Out-Null
'{"extensions":{"ui":{"developer_mode":true}},"intl":{"accept_languages":"ar"}}' | Out-File "$ud\Default\Preferences" -Encoding ascii
'{"intl":{"app_locale":"ar"}}' | Out-File "$ud\Local State" -Encoding ascii
$env:LANGUAGE='ar'
foreach ($t in @(@('extensions','chrome://extensions/'),@('store','https://chromewebstore.google.com/detail/ublock-origin/cjpalhdlnbpafiamejdnhcphjbkeiagm?hl=ar'))) {
  Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
  Start-Sleep -Seconds 2
  Start-Process $chrome -ArgumentList "--user-data-dir=$ud","--lang=ar","--no-first-run","--no-default-browser-check","--start-maximized",$t[1]
  Start-Sleep -Seconds 14; Full "chrome-ar-$($t[0])"
}
Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
