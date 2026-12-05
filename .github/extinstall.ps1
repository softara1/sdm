param([string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
New-Item -ItemType Directory -Force $Out | Out-Null
$R = (Resolve-Path 'sdm\target\extension').Path
$W = Join-Path $env:RUNNER_TEMP 'extsrc'; New-Item -ItemType Directory -Force $W | Out-Null
Copy-Item "$R\chromium" "$W\chromium" -Recurse -Force
$m = Get-Content "$W\chromium\manifest.json" -Raw | ConvertFrom-Json; $m.PSObject.Properties.Remove('key')
$m | ConvertTo-Json -Depth 10 | Set-Content "$W\chromium\manifest.json" -Encoding utf8
pip install cryptography -q 2>&1 | Select-Object -Last 1
$crx = "$W\sdm.crx"; $id = (python .github\extinstall.py "$W\chromium" $crx).Trim()
"test extension id: $id" | Tee-Object "$Out\log.txt" -Append
$srv = Join-Path $env:RUNNER_TEMP 'upd'; New-Item -ItemType Directory -Force $srv | Out-Null
Copy-Item $crx $srv; Copy-Item "$R\sdm-firefox.xpi" $srv
$fileUrl = 'file:///' + ($srv -replace '\\','/')
foreach ($base in @($fileUrl,'http://127.0.0.1:8124')) { }
@"
<?xml version='1.0' encoding='UTF-8'?><gupdate xmlns='http://www.google.com/update2/response' protocol='2.0'><app appid='$id'><updatecheck codebase='http://127.0.0.1:8124/sdm.crx' version='1.0.0'/></app></gupdate>
"@ | Set-Content "$srv\update.xml" -Encoding ascii
@"
<?xml version='1.0' encoding='UTF-8'?><gupdate xmlns='http://www.google.com/update2/response' protocol='2.0'><app appid='$id'><updatecheck codebase='$fileUrl/sdm.crx' version='1.0.0'/></app></gupdate>
"@ | Set-Content "$srv\update-file.xml" -Encoding ascii
@'
import http.server, os, sys
os.chdir(sys.argv[1]); http.server.ThreadingHTTPServer(('127.0.0.1',8124),http.server.SimpleHTTPRequestHandler).serve_forever()
'@ | Out-File "$env:RUNNER_TEMP\srv2.py" -Encoding ascii
Start-Process python -ArgumentList "$env:RUNNER_TEMP\srv2.py",$srv -WindowStyle Hidden; Start-Sleep 3
function Snap($n){ $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out\$n.png"); $g.Dispose(); $im.Dispose() }
function L($m){ $m | Tee-Object "$Out\log.txt" -Append }
$chrome='C:\Program Files\Google\Chrome\Application\chrome.exe'
$edge='C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe'
L ("Chrome: " + (Get-Item $chrome).VersionInfo.ProductVersion + "  Edge: " + (Get-Item $edge).VersionInfo.ProductVersion)
function Clean($vendor){
  foreach ($p in "HKCU:\Software\$vendor\Extensions","HKLM:\Software\$vendor\Extensions","HKCU:\Software\Policies\$vendor","HKLM:\Software\Policies\$vendor","HKLM:\Software\Wow6432Node\$vendor\Extensions") { Remove-Item $p -Recurse -Force -ErrorAction SilentlyContinue }
}
function Run($label,$exe,$vendor,$setup,$extra=@()){
  Get-Process chrome,msedge,brave -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
  Clean 'Google\Chrome'; Clean 'Microsoft\Edge'; Clean 'BraveSoftware\Brave-Browser'
  & $setup
  $ud = Join-Path $env:RUNNER_TEMP "ud-$label"; Remove-Item $ud -Recurse -Force -ErrorAction SilentlyContinue
  Start-Process $exe -ArgumentList (@("--user-data-dir=$ud","--no-first-run","--no-default-browser-check","--window-position=0,0","--window-size=1100,750","chrome://extensions") + $extra) 
  Start-Sleep 40
  Snap "$label-extensions"
  Get-Process chrome,msedge,brave -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep 3
  $hits = Get-ChildItem $ud -Recurse -Include 'Secure Preferences','Preferences' -ErrorAction SilentlyContinue | Where-Object { (Get-Content $_.FullName -Raw) -match ($id + '|extsrc') }
  L "$label : profile files mentioning the extension: $(@($hits).Count)"
  foreach ($h in $hits) { $j = Get-Content $h.FullName -Raw | ConvertFrom-Json; foreach ($k in $j.extensions.settings.PSObject.Properties) { $e=$k.Value; if ($k.Name -eq $id -or "$($e.path)" -match 'extsrc') { L "$label : state=$($e.state) location=$($e.location) disable_reasons=$($e.disable_reasons) path=$($e.path)" } } }
  $inst = Get-ChildItem "$ud\Default\Extensions\$id" -ErrorAction SilentlyContinue; L "$label : extension folder in profile: $(@($inst).Count)"
}
choco install brave -y --no-progress 2>&1 | Select-Object -Last 2 | Out-File "$Out\braveinstall.txt"
$brave=(Get-ChildItem 'C:\Program Files','C:\Program Files (x86)',"$env:LOCALAPPDATA" -Recurse -Filter brave.exe -ErrorAction SilentlyContinue | Select-Object -First 1).FullName
$list=@(@('chrome',$chrome,'Google\Chrome'),@('edge',$edge,'Microsoft\Edge'))
if ($brave) { L ("Brave: " + (Get-Item $brave).VersionInfo.ProductVersion); $list += ,@('brave',$brave,'BraveSoftware\Brave-Browser') } else { L 'Brave not installed' }
foreach ($t in $list) {
  $n=$t[0]; $e=$t[1]; $v=$t[2]
  Run "$n-1-hkcu-ext-path" $e $v { New-Item "HKCU:\Software\$v\Extensions\$id" -Force | Out-Null; Set-ItemProperty "HKCU:\Software\$v\Extensions\$id" path $crx; Set-ItemProperty "HKCU:\Software\$v\Extensions\$id" version '1.0.0' }
  Run "$n-2-hkcu-ext-updateurl" $e $v { New-Item "HKCU:\Software\$v\Extensions\$id" -Force | Out-Null; Set-ItemProperty "HKCU:\Software\$v\Extensions\$id" update_url 'http://127.0.0.1:8124/update.xml' }
  Run "$n-3-hklm-ext-path" $e $v { New-Item "HKLM:\Software\Wow6432Node\$v\Extensions\$id" -Force | Out-Null; Set-ItemProperty "HKLM:\Software\Wow6432Node\$v\Extensions\$id" path $crx; Set-ItemProperty "HKLM:\Software\Wow6432Node\$v\Extensions\$id" version '1.0.0' }
  Run "$n-4-hkcu-policy-forcelist" $e $v { New-Item "HKCU:\Software\Policies\$v\ExtensionInstallForcelist" -Force | Out-Null; Set-ItemProperty "HKCU:\Software\Policies\$v\ExtensionInstallForcelist" 1 "$id;http://127.0.0.1:8124/update.xml" }
  Run "$n-6-load-extension-flag" $e $v { } @('--disable-features=DisableLoadExtensionCommandLineSwitch',"--load-extension=$W\chromium")
  Run "$n-5-hklm-policy-forcelist" $e $v { New-Item "HKLM:\Software\Policies\$v\ExtensionInstallForcelist" -Force | Out-Null; Set-ItemProperty "HKLM:\Software\Policies\$v\ExtensionInstallForcelist" 1 "$id;http://127.0.0.1:8124/update.xml" }
}
Clean 'Google\Chrome'; Clean 'Microsoft\Edge'
# Firefox release: unsigned xpi through the registry key and through policies.json
choco install firefox -y --no-progress 2>&1 | Select-Object -Last 2 | Out-File "$Out\ffinstall.txt"
$ff='C:\Program Files\Mozilla Firefox\firefox.exe'
if (Test-Path $ff) {
  L ("Firefox: " + (Get-Item $ff).VersionInfo.ProductVersion)
  $xpi = "$srv\sdm-firefox.xpi"; $fid='integration@sdm.softara'
  function FFRun($label,$setup){
    Get-Process firefox -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
    Remove-Item 'HKCU:\Software\Mozilla\Firefox\Extensions' -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item 'C:\Program Files\Mozilla Firefox\distribution' -Recurse -Force -ErrorAction SilentlyContinue
    & $setup
    $prof = Join-Path $env:RUNNER_TEMP "ffp-$label"; Remove-Item $prof -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory $prof | Out-Null
    'user_pref("browser.aboutwelcome.enabled", false);user_pref("datareporting.policy.dataSubmissionPolicyBypassNotification", true);user_pref("browser.shell.checkDefaultBrowser", false);' | Set-Content "$prof\user.js" -Encoding ascii
    Start-Process $ff -ArgumentList @('-profile',$prof,'-no-remote','about:addons'); Start-Sleep 60; Snap "$label-addons"
    Get-Process firefox -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep 3
    if (Test-Path "$prof\extensions.json") { $j = Get-Content "$prof\extensions.json" -Raw | ConvertFrom-Json; $a = $j.addons | Where-Object { $_.id -eq $fid }; if ($a) { L "$label : found id=$($a.id) active=$($a.active) userDisabled=$($a.userDisabled) appDisabled=$($a.appDisabled) signedState=$($a.signedState) location=$($a.location)" } else { L "$label : not in extensions.json; addons present: $(($j.addons | ForEach-Object { $_.id }) -join ', ')" } } else { L "$label : no extensions.json" }
  }
  FFRun 'firefox-1-hkcu-registry' { New-Item "HKCU:\Software\Mozilla\Firefox\Extensions" -Force | Out-Null; Set-ItemProperty "HKCU:\Software\Mozilla\Firefox\Extensions" $fid $xpi }
  FFRun 'firefox-2-policies-json' { New-Item -ItemType Directory 'C:\Program Files\Mozilla Firefox\distribution' | Out-Null; $u='file:///'+($xpi -replace '\\','/'); (@{policies=@{ExtensionSettings=@{$fid=@{installation_mode='force_installed';install_url=$u}}}} | ConvertTo-Json -Depth 8) | Set-Content 'C:\Program Files\Mozilla Firefox\distribution\policies.json' -Encoding ascii }
}
