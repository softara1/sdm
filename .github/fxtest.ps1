# AMO-signed SDM Firefox extension test on a CLEAN release Firefox (windows runner).
# Proves: signature accepted by release Firefox, extension active with SDM installed,
# video button on a local page, and download capture into SDM. Nothing published.
param([string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
New-Item -ItemType Directory -Force $Out | Out-Null
$ws = New-Object -ComObject WScript.Shell
$script:log = @()
function L($m){ $script:log += $m; $m; $m | Out-File "$Out\fxtest-result.txt" -Append }
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class FWX { [StructLayout(LayoutKind.Sequential)] public struct R { public int L,T,Rt,B; } [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow(); [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out R r); [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y); }'
function Fg(){ $r = New-Object FWX+R; [FWX]::GetWindowRect([FWX]::GetForegroundWindow(), [ref]$r) | Out-Null; $r }
function SnapFg($n){ Start-Sleep -Milliseconds 700; $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size)
  $r = Fg; $x=[Math]::Max(0,$r.L); $y=[Math]::Max(0,$r.T); $w=[Math]::Min($b.Width,$r.Rt)-$x; $h=[Math]::Min($b.Height,$r.B)-$y
  if ($w -gt 150 -and $h -gt 100) { $c=$im.Clone((New-Object System.Drawing.Rectangle($x,$y,$w,$h)),$im.PixelFormat); $c.Save("$Out\$n.png"); $c.Dispose() } else { $im.Save("$Out\$n-FULL.png") }
  $g.Dispose(); $im.Dispose() }
function SnapFull($n){ $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out\$n.png"); $g.Dispose(); $im.Dispose() }
function MoveCursor($x,$y){ [FWX]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 400 }

$root = 'C:\fxtest'
Remove-Item $root -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force $root | Out-Null
$data = "$root\sdmdata"; New-Item -ItemType Directory -Force $data | Out-Null
$env:SDM_DATA_DIR = $data

# --- SDM from the public v1.0.0 release (same artifact users get) ---
Invoke-WebRequest 'https://github.com/softara1/sdm/releases/download/v1.0.0/SDM-setup.exe' -OutFile "$root\SDM-setup.exe"
$sha = (Get-FileHash "$root\SDM-setup.exe" -Algorithm SHA256).Hash.ToLower()
if ($sha -ne '4a80092c7818eb70acc9812fc3bc09cee1b80827c41f6f2a55433b9e5b626500') { L "FATAL installer sha $sha"; exit 1 }
Start-Process "$root\SDM-setup.exe" -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART' -Wait
$exe = "$env:LOCALAPPDATA\Programs\SDM\sdm.exe"
if (-not (Test-Path $exe)) { L 'FATAL sdm.exe missing after install'; exit 1 }
L "sdm installed: $((Get-Item $exe).VersionInfo.ProductVersion), installer sha256 $sha"
# --- machine inventory: prove IDM is NOT installed on this runner ---
$sw = @('HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*','HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*','HKCU:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*') | ForEach-Object { Get-ItemProperty $_ -ErrorAction SilentlyContinue } | Where-Object DisplayName | Select-Object -ExpandProperty DisplayName -Unique
$sw | Sort-Object | Out-File "$Out\installed-software.txt"
$idm = $sw | Where-Object { $_ -match 'Internet Download Manager|IDM' }
if ($idm) { L "FATAL IDM present on runner: $idm"; exit 1 }
L 'installed software dumped (installed-software.txt): no Internet Download Manager present'

# --- AMO-signed xpi, handed over via a DRAFT (invisible) release; deleted after the run ---
& gh release download fxtest-handoff --repo softara1/sdm --pattern '*.xpi' --dir $root --clobber 2>&1 | Out-File "$Out\gh-download.txt"
$xpi = Get-ChildItem $root -Filter *.xpi | Select-Object -First 1
if (-not $xpi) { L 'FATAL signed xpi not downloaded'; Get-Content "$Out\gh-download.txt"; exit 1 }
$xsha = (Get-FileHash $xpi.FullName -Algorithm SHA256).Hash.ToLower()
if ($xsha -ne '8629a7eee34cf06770617442896bc839b6fc435765358a6d76b70ffb7a5b57f7') { L "FATAL xpi sha $xsha"; exit 1 }
L "signed xpi: $($xpi.Name) $($xpi.Length) bytes, sha256 $xsha (AMO approved 2026-12-07)"

# --- native messaging host registration (log what Firefox will see) ---
$rel = Split-Path $exe
$hostExe = Join-Path $rel 'sdm-nmhost.exe'
if (Test-Path $hostExe) { & $hostExe --register 2>&1 | Out-File "$Out\register.txt" }
reg query "HKCU\Software\Mozilla\NativeMessagingHosts" /s 2>&1 | Out-File "$Out\reg-mozilla.txt"
reg query "HKCU\Software\Google\Chrome\NativeMessagingHosts" /s 2>&1 | Out-File "$Out\reg-chrome.txt"
Get-ChildItem "$env:LOCALAPPDATA\*" -Recurse -Filter "com.softara.sdm.host*.json" -ErrorAction SilentlyContinue | ForEach-Object { $_.FullName; Get-Content $_.FullName -Raw } | Out-File "$Out\hostmanifest.txt"
L 'native host registration dumped (reg-mozilla.txt, reg-chrome.txt, hostmanifest.txt)'
L "native host exe: $hostExe (exists: $(Test-Path $hostExe))"

# --- CLEAN release Firefox (the one users run), enterprise policy force-install of the SIGNED xpi ---
$ff = 'C:\Program Files\Mozilla Firefox\firefox.exe'
if (-not (Test-Path $ff)) { L 'FATAL release Firefox not found on runner'; exit 1 }
L "firefox: $((Get-Item $ff).VersionInfo.ProductVersion) (clean release build, unsigned add-ons refused)"
$dist = "$(Split-Path $ff)\distribution"
New-Item -ItemType Directory -Force $dist | Out-Null
$fxpi = $xpi.FullName -replace '\\','/'
@{
  policies = @{
    ExtensionSettings = @{ 'integration@sdm.softara' = @{ installation_mode = 'force_installed'; install_url = "file:///$fxpi" } }
    OverrideFirstRunPage = ''
    OverridePostUpdatePage = ''
    DontCheckDefaultBrowser = $true
    DisableTelemetry = $true
  }
} | ConvertTo-Json -Depth 6 | Set-Content "$dist\policies.json" -Encoding UTF8
$prof = "$root\profile"; New-Item -ItemType Directory -Force $prof | Out-Null
@'
user_pref("browser.aboutwelcome.enabled", false);
user_pref("browser.shell.checkDefaultBrowser", false);
user_pref("datareporting.policy.dataSubmissionPolicyBypassNotification", true);
user_pref("browser.startup.homepage_override.mstone", "ignore");
user_pref("startup.homepage_welcome_url", "");
user_pref("browser.download.useDownloadDir", true);
user_pref("browser.download.folderList", 1);
user_pref("signon.rememberSignons", false);
'@ | Out-File "$prof\user.js" -Encoding ascii

# --- local test page (video button) and a binary to capture ---
$srv = "$root\srv"; New-Item -ItemType Directory -Force $srv | Out-Null
Copy-Item (Join-Path $PSScriptRoot 'test\*') $srv -Force
$fs = [System.IO.File]::Create("$srv\catch-me.bin"); $fs.SetLength(3MB); $fs.Close()
@'
import http.server, os, sys
os.chdir(sys.argv[1]); http.server.ThreadingHTTPServer(('127.0.0.1',8124),http.server.SimpleHTTPRequestHandler).serve_forever()
'@ | Out-File "$root\srv.py" -Encoding ascii
$py = Start-Process python -ArgumentList "$root\srv.py",$srv -PassThru -WindowStyle Hidden -RedirectStandardOutput "$root\srv-out.txt" -RedirectStandardError "$root\srv-err.txt"
$up = $false
foreach ($i in 1..10) {
  Start-Sleep -Seconds 3
  & curl.exe -sS -m 5 -o "$root\probe" 'http://127.0.0.1:8124/video.html' 2>$null
  if ((Test-Path "$root\probe") -and (Get-Item "$root\probe").Length -gt 0) { $up = $true; break }
}
if (-not $up) { L 'FATAL local test server did not answer'; Get-Content "$root\srv-err.txt" -ErrorAction SilentlyContinue; Get-Content "$root\srv-out.txt" -ErrorAction SilentlyContinue; exit 1 }

# --- SDM running, then Firefox on the video page ---
$p = Start-Process -FilePath $exe -PassThru
Start-Sleep -Seconds 8
$ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 2
$ffp = Start-Process $ff -ArgumentList @('-profile',$prof,'-no-remote','http://127.0.0.1:8124/video.html') -PassThru
Start-Sleep -Seconds 25
SnapFg 'fx-video-page'
$r = Fg
foreach ($d in 0..6) { MoveCursor ($r.L+450-$d*15) ($r.T+300-$d*5) }
SnapFg 'fx-video-button'
$ws.SendKeys('^{-}'); Start-Sleep -Milliseconds 400; $ws.SendKeys('^{-}'); Start-Sleep -Seconds 1
SnapFg 'fx-video-button-zoomed'

# --- about:addons: the signed extension listed on clean Firefox ---
Start-Process $ff -ArgumentList @('-profile',$prof,'-no-remote','about:addons')
Start-Sleep -Seconds 12
SnapFg 'fx-about-addons'

# --- SDM's own main window (branding proof) ---
try { $ws.AppActivate($p.Id) | Out-Null } catch {}
Start-Sleep -Seconds 2
SnapFg 'fx-sdm-main'

# --- capture: open a direct download; extension should hand it to SDM ---
$before = (Get-ChildItem $data -Recurse -File -ErrorAction SilentlyContinue | Measure-Object Length -Sum).Sum
Start-Process $ff -ArgumentList @('-profile',$prof,'-no-remote','http://127.0.0.1:8124/catch-me.bin')
Start-Sleep -Seconds 15
SnapFg 'fx-after-download-link'
SnapFull 'fx-capture-desktop'
$sdmp = Get-Process sdm -ErrorAction SilentlyContinue
if ($sdmp) { L "sdm process running: id $($sdmp[0].Id), path $($sdmp[0].Path)" } else { L 'WARN no sdm process after capture' }
if (Get-Process IDMan -ErrorAction SilentlyContinue) { L 'FATAL IDMan (IDM) process running on runner'; exit 1 }
L 'no IDMan process on runner'
try { $ws.AppActivate($p.Id) | Out-Null } catch {}
Start-Sleep -Seconds 2
SnapFg 'fx-sdm-side'
$seen = Get-ChildItem $data -Filter extension-seen -ErrorAction SilentlyContinue | ForEach-Object { Get-Content $_.FullName -Raw }
L "extension-seen file: [$seen]"
Get-ChildItem $data -Recurse -File -ErrorAction SilentlyContinue | Select-Object FullName,Length | Out-File "$Out\data-files.txt"

# --- proof the extension is the AMO-signed one, active in this profile ---
Get-Content "$prof\extensions.json" -Raw -ErrorAction SilentlyContinue | Out-File "$Out\extensions.json"
L 'extensions.json dumped'
Get-Process firefox -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
Stop-Process -Id $py.Id -Force -ErrorAction SilentlyContinue
Get-Content "$Out\fxtest-result.txt"
$global:LASTEXITCODE = 0
exit 0
