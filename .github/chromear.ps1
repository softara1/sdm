param([string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
New-Item -ItemType Directory -Force $Out | Out-Null
function Full($n){ $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out/$n.png"); $g.Dispose(); $im.Dispose() }
$chrome = 'C:\Program Files\Google\Chrome\Application\chrome.exe'
$ext = (Resolve-Path 'munazzil-rs\extension').Path
$ud = Join-Path $env:RUNNER_TEMP 'ar-profile'; Remove-Item $ud -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force "$ud\Default" | Out-Null
'{"extensions":{"ui":{"developer_mode":true}},"intl":{"accept_languages":"ar"}}' | Out-File "$ud\Default\Preferences" -Encoding ascii
'{"intl":{"app_locale":"ar"}}' | Out-File "$ud\Local State" -Encoding ascii
function Run($url,$name,$wait=15,$extra=@()){
  Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
  Start-Sleep -Seconds 3
  $a = @("--user-data-dir=$ud","--lang=ar","--no-first-run","--no-default-browser-check","--new-window","--window-size=1000,720") + $extra + @($url)
  Start-Process $chrome -ArgumentList $a
  Start-Sleep -Seconds $wait; Full $name
}
# 1. load our extension unpacked, show chrome://extensions
Run 'chrome://extensions/' 'ar-1-extensions' 15 @("--load-extension=$ext")
Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force; Start-Sleep -Seconds 3
$id = $null
foreach ($f in 'Default\Secure Preferences','Default\Preferences') { $p="$ud\$f"; if (Test-Path $p) { $j = Get-Content $p -Raw | ConvertFrom-Json; foreach ($k in $j.extensions.settings.PSObject.Properties) { if ($k.Value.path -and $k.Value.path -like '*extension*') { $id = $k.Name } } } }
"ext id: $id" | Out-File "$Out\info.txt"
if ($id) {
  Run "chrome://extensions/?id=$id" 'ar-2-extension-details' 15 @("--load-extension=$ext")
}
# 2. real store page, then try Add to Chrome
Run 'https://chromewebstore.google.com/detail/ublock-origin-lite/ddkjiahejlhfcafbddmgiahcphecmpfh?hl=ar' 'ar-3-store' 20
$ws = New-Object -ComObject WScript.Shell
Get-Process chrome -ErrorAction SilentlyContinue | Stop-Process -Force
