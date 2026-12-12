param([string]$Setup,[string]$Mode,[string]$Shots)
$ErrorActionPreference='Stop'
$Setup=(Resolve-Path $Setup).Path
New-Item -ItemType Directory -Force $Shots | Out-Null
$Shots=(Resolve-Path $Shots).Path
$hash=(Get-FileHash -Algorithm SHA256 $Setup).Hash
if ($hash -ne '97433cf9dd29796b476fecc82773f2a46243e90f9d429caa1ee80f24cb38295d') { throw 'Wrong review installer' }
Write-Host "Verified candidate SHA256: $hash"
Add-Type -AssemblyName System.Windows.Forms,System.Drawing,UIAutomationClient,UIAutomationTypes
Add-Type @'
using System;
using System.Text;
using System.Runtime.InteropServices;
public static class ReviewUI {
 [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h,int cmd);
 [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
 [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] public static extern int GetWindowText(IntPtr h,StringBuilder text,int n);
 [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y);
 [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint a,uint b,uint c,UIntPtr d);
 public static string Title(){ var b=new StringBuilder(512); GetWindowText(GetForegroundWindow(),b,b.Capacity); return b.ToString(); }
}
'@
function Hide-Term {
 Get-Process pwsh,powershell,cmd,conhost,WindowsTerminal,OpenConsole -ErrorAction SilentlyContinue | Where-Object MainWindowHandle -ne 0 | ForEach-Object { [ReviewUI]::ShowWindow($_.MainWindowHandle,6)|Out-Null }
}
function Snap($name) {
 Start-Sleep -Milliseconds 700
 $b=[Windows.Forms.Screen]::PrimaryScreen.Bounds
 $im=[Drawing.Bitmap]::new($b.Width,$b.Height)
 $g=[Drawing.Graphics]::FromImage($im)
 try { $g.CopyFromScreen($b.Location,[Drawing.Point]::Empty,$im.Size); $im.Save((Join-Path $Shots "$name.png"),[Drawing.Imaging.ImageFormat]::Png) } finally { $g.Dispose(); $im.Dispose() }
 Write-Host "Screenshot $name foreground: $([ReviewUI]::Title())"
}
function Need($ok,$what) { if (!$ok) { throw $what }; Write-Host "PASS: $what" }
function Wait-For([scriptblock]$pred,[int]$secs=25) {
 $until=(Get-Date).AddSeconds($secs)
 do { $r=&$pred; if ($r) {return $r}; Start-Sleep -Milliseconds 350 } while ((Get-Date) -lt $until)
 return $null
}
$ws=New-Object -ComObject WScript.Shell
function Keys($s) { $ws.SendKeys($s); Start-Sleep -Milliseconds 700 }
function Activate($p) { $p.Refresh(); if ($p.MainWindowHandle -ne 0) { [ReviewUI]::SetForegroundWindow($p.MainWindowHandle) | Out-Null }; $ws.AppActivate($p.Id)|Out-Null; Start-Sleep -Milliseconds 600 }
function Click-Point([int]$x,[int]$y) {
 [ReviewUI]::SetCursorPos($x,$y)|Out-Null
 Start-Sleep -Milliseconds 250
 [ReviewUI]::mouse_event(2,0,0,0,[UIntPtr]::Zero); [ReviewUI]::mouse_event(4,0,0,0,[UIntPtr]::Zero)
 Start-Sleep -Milliseconds 550
}
function Click-Element($elem) {
 $r=$elem.Current.BoundingRectangle
 if ($r.IsEmpty -or $r.Width -lt 2) { return $false }
 [ReviewUI]::SetCursorPos([int]($r.X+$r.Width/2),[int]($r.Y+$r.Height/2))|Out-Null
 [ReviewUI]::mouse_event(2,0,0,0,[UIntPtr]::Zero); [ReviewUI]::mouse_event(4,0,0,0,[UIntPtr]::Zero)
 return $true
}
function Named([string]$name) {
 $cond=[System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::NameProperty,$name)
 $root=[System.Windows.Automation.AutomationElement]::FromHandle([ReviewUI]::GetForegroundWindow())
 $root.FindFirst([System.Windows.Automation.TreeScope]::Descendants,$cond)
}
$root=Join-Path $env:RUNNER_TEMP 'sdm-review-synthetic'
New-Item -ItemType Directory -Force $root | Out-Null
$env:SDM_DATA_DIR=Join-Path $root 'data'
New-Item -ItemType Directory -Force $env:SDM_DATA_DIR | Out-Null
$exe="$env:LOCALAPPDATA\Programs\SDM\sdm.exe"
$cli="$env:LOCALAPPDATA\Programs\SDM\sdm-cli.exe"
Hide-Term
if ($Mode -in @('wizard','wizard-ar')) {
 $arWizard=$Mode -eq 'wizard-ar'
 $wizLang=if ($arWizard) {'/LANG=lang_ar'} else {'/LANG=lang_en'}
 $ui=Start-Process $Setup -ArgumentList $wizLang,'/CURRENTUSER','/NORESTART','/TASKS=browser' -PassThru
 $w=Wait-For { Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowHandle -ne 0 -and $_.MainWindowTitle -match 'Setup.*(SDM|Sudan Download Manager)|(SDM|Sudan Download Manager).*Setup|تثبيت.*سودان|إعداد.*سودان' } | Select-Object -First 1 } 45
 if (!$w) { Snap 'wizard-unresolved'; $ui.Refresh(); Write-Host "Setup process exited: $($ui.HasExited), foreground: $([ReviewUI]::Title())" }
 Need ($null -ne $w) 'Installer window opened'
 Activate $w
 for ($i=1;$i -le 8;$i++) {
   Snap ('wizard-{0:00}' -f $i)
   $finish=Named 'Finish'
   if (!$finish) { $finish=Named 'إنهاء' }
   if ($finish) { Need (Test-Path $exe) 'Wizard reached Finish and installed the application'; Keys '{ENTER}'; break }
   $next=Named 'Next >'
   if (!$next) { $next=Named 'Install' }
   if (!$next) { $next=Named 'التالي' }
   if (!$next) { $next=Named 'تثبيت' }
   if ($next) { Click-Element $next|Out-Null } elseif ($i -lt 4) { Keys '{ENTER}' }; Start-Sleep -Seconds 3
 }
 if (-not (Test-Path $exe)) { throw 'Wizard did not install application' }
 $ui.WaitForExit(20000)|Out-Null
 Need ($ui.HasExited -and $ui.ExitCode -eq 0) 'Visible installation exited successfully'
 return
}
$installer=Start-Process $Setup -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART','/CURRENTUSER','/TASKS=browser' -Wait -PassThru
Need ($installer.ExitCode -eq 0 -and (Test-Path $exe) -and (Test-Path $cli)) 'Exact installer installed the app and CLI'
$src=Join-Path $root 'files'; $dest=Join-Path $root 'downloads'
New-Item -ItemType Directory -Force $src,$dest | Out-Null
$latest=@{ tag_name='v1.0.2'; body='Local review fixture'; html_url='http://127.0.0.1:8130/files/latest.json'; assets=@() }
$latest | ConvertTo-Json | Set-Content "$src\latest.json"
$env:SDM_UPDATE_FEED='http://127.0.0.1:8130/files/latest.json'
$env:SDM_OPEN_LOG=Join-Path $root 'opens.txt'
$bin=New-Object byte[] (8MB)
$rng=[Random]::new(19)
foreach ($n in 'big','second','third') { $rng.NextBytes($bin); [IO.File]::WriteAllBytes("$src\$n.bin",$bin) }
[IO.File]::WriteAllBytes("$src\pair-proof.bin",[byte[]](33,55,77,99))
$page=@'
import http.server, sys, urllib.parse
from pathlib import Path
root=Path(sys.argv[1]); old=sys.argv
class H(http.server.SimpleHTTPRequestHandler):
    def do_GET(self):
        u=urllib.parse.urlsplit(self.path)
        if u.path=='/page':
            b=b'<a id="link" href="/pair-proof.bin" download>Download review sample</a>'
            self.send_response(200); self.send_header('Content-Type','text/html'); self.send_header('Content-Length',str(len(b))); self.end_headers(); self.wfile.write(b)
        else: super().do_GET()
    def translate_path(self,p): return str(root / Path(urllib.parse.urlsplit(p).path).name)
http.server.ThreadingHTTPServer(('127.0.0.1',8132),H).serve_forever()
'@
$page | Set-Content "$root\page.py"
$serve=Start-Process python -WindowStyle Hidden -ArgumentList ('"{0}" "{1}"' -f (Join-Path $PSScriptRoot 'httpsrv.py'),$src) -PassThru
$web=Start-Process python -WindowStyle Hidden -ArgumentList ('"{0}" "{1}"' -f "$root\page.py",$src) -PassThru
$lang=if ($Mode -eq 'pairing') {'en'} else {'ar'}
$seed=@{ next_id=1; items=@(); version=2; settings=@{ language=$lang; language_asked=$true; helpers_asked=$true; extension_asked=$true; update_check=$false; drop_target=$false; torrent_dht=$false; torrent_lsd=$false; torrent_upnp=$false; torrent_incoming=$false; show_complete=($Mode -eq 'progress'); max_connections=2; automation_api=$true; remote_on=($Mode -eq 'pairing'); remote_port=18464; remote_listen='127.0.0.1' } }
$seed | ConvertTo-Json -Depth 8 | Set-Content (Join-Path $env:SDM_DATA_DIR 'downloads.json')
if ($Mode -eq 'crash') {
  New-NetFirewallRule -DisplayName 'SDM review crash: block outbound' -Direction Outbound -Action Block -Program $exe | Out-Null
  $env:SDM_CRASH_TEST='1'
}
$app=Start-Process $exe -PassThru
function App([string[]]$a) { Start-Process $exe -ArgumentList $a | Out-Null; Start-Sleep -Milliseconds 1300 }
function Catalog { try { $d=(& $cli status | Out-String | ConvertFrom-Json); return $d } catch { return $null } }
function Item($file) { $s=Catalog; if($s){return @($s.downloads) | Where-Object file -eq $file | Select-Object -First 1} }
function Run-SdmCli([string[]]$a) { $out=& $cli @a; if ($LASTEXITCODE -ne 0) {throw "CLI action failed: $($a[0])"} }
function Show($n,$spec) { App @('/show',$spec); Start-Sleep -Seconds 2; Snap $n; Keys '{ESC}' }
try {
 Need (Wait-For { $app.Refresh(); $app.MainWindowHandle -ne 0 } 35) 'Installed application opened'
 Activate $app
 Need (Wait-For { $null -ne (Catalog) } 20) 'Automation API ready on the isolated instance'
 Run-SdmCli @('api','on')
 if ($Mode -eq 'crash') {
   Start-Sleep -Seconds 4
   App @('/show','crash-test:spin')
   $report=Wait-For { Get-Process sdm -ErrorAction SilentlyContinue | Where-Object MainWindowTitle -Match 'تقرير تعطل|SDM crash report' | Select-Object -First 1 } 30
   Need ($null -ne $report) 'Synthetic responsiveness test opened the crash report window'
   Activate $report
   Snap 'synthetic-crash-window-internal'
   return
 }
 if ($Mode -eq 'remaining-dialogs') {
   function ReviewMenuItem([string[]]$names) {
     foreach($name in $names) {
       $rootUi=[System.Windows.Automation.AutomationElement]::RootElement
       $cond=[System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::NameProperty,$name)
       foreach($el in $rootUi.FindAll([System.Windows.Automation.TreeScope]::Descendants,$cond)) {
         if ($el.Current.ProcessId -eq $app.Id -and -not $el.Current.IsOffscreen -and (Click-Element $el)) { Start-Sleep -Milliseconds 700; return $true }
       }
     }
     return $false
   }
   Show 'playlist-synthetic-ar' 'video-playlist:7'
   App @('/show','menu:0')
   if (ReviewMenuItem @('إضافة رابط مغناطيسي...','Add magnet link...')) { Snap 'add-magnet-ar'; Keys '{ESC}' } else { Write-Host 'UNVERIFIED: Magnet menu automation target missing' }
   $fixture='http://127.0.0.1:8130/files/pair-proof.bin'
   App @('/d',$fixture,'/p',('"'+$dest+'"'),'/n')
   Need (Wait-For { (Item 'pair-proof.bin').status -eq 'Complete' } 25) 'Local file fixture ready for transfer dialogs'
   Keys '{ESC}'; Keys '{ESC}'
   $exportFile=Join-Path $root 'review-export.txt'
   App @('/show','menu:0')
   $exportParent=ReviewMenuItem @('تصدير','Export')
   if (!$exportParent) { App @('/show','menu:0'); Keys 'x' }
   if (ReviewMenuItem @('إلى ملف نصي...','To text file...')) {
      if (!(Wait-For { [ReviewUI]::Title() -match '^(تصدير|Export)$' } 8)) {
        App @('/show','menu:0')
        if (ReviewMenuItem @('تصدير','Export')) { Keys '{RIGHT}'; Keys '{DOWN}'; Keys '{ENTER}' }
      }
      $picker=Wait-For { [ReviewUI]::Title() -match '^(تصدير|Export)$' } 5
      Snap 'export-text-picker-ar'
      if ($picker) { Keys $exportFile; Keys '{ENTER}' }
      $exists=Wait-For {Test-Path $exportFile} 8
      Write-Host "Local export contains test URL: $([bool]($exists -and ((Get-Content $exportFile) -contains $fixture)))"
   } else { Write-Host 'UNVERIFIED: Export submenu automation target missing' }
   Keys '{ESC}'; Keys '{ESC}'
   $importFile=Join-Path $root 'review-import.txt'
   'http://127.0.0.1:8130/files/second.bin' | Set-Content $importFile
   App @('/show','menu:0')
   $importParent=ReviewMenuItem @('استيراد','Import')
   if (!$importParent) { App @('/show','menu:0'); Keys 'i' }
   if (ReviewMenuItem @('من ملف نصي...','From text file...')) {
      Snap 'import-text-picker-ar'
      Keys $importFile; Keys '{ENTER}'; Start-Sleep -Seconds 3
      Snap 'import-text-preview-ar'
      Keys '{ESC}'
   } else { Write-Host 'UNVERIFIED: Import submenu automation target missing' }
   return
 }
 if ($Mode -in @('refresh-pasted','refresh-captured')) {
   $old='http://127.0.0.1:8130/tok/AAA/big.bin'
   $new='http://127.0.0.1:8130/tok/BBB/big.bin'
   $source='http://127.0.0.1:8130/page.html'
   New-Item -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' -Force | Out-Null
   New-ItemProperty -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' -Name HideFirstRunExperience -Value 1 -PropertyType DWord -Force | Out-Null
   # The fixtures run on loopback; replace this job's generic server with the expiring-link server.
   Stop-Process -Id $serve.Id -Force
   $serve=Start-Process python -WindowStyle Hidden -ArgumentList ('"{0}" "{1}"' -f (Join-Path $PSScriptRoot 'httpsrv2.py'),$src) -PassThru
   Start-Sleep -Seconds 2
   if ($Mode -eq 'refresh-captured') {
     $ep=Get-Content (Join-Path $env:SDM_DATA_DIR 'ipc.json') -Raw | ConvertFrom-Json
     $c=[Net.Sockets.TcpClient]::new('127.0.0.1',[int]$ep.port)
     try {
       $msg=@{ token=$ep.token; url=$old; referer=$source; dir=$dest; silent=$true; user_agent='SDM isolated review fixture' } | ConvertTo-Json -Compress
       $b=[Text.Encoding]::UTF8.GetBytes($msg+"`n"); $c.GetStream().Write($b,0,$b.Length); $c.GetStream().Flush()
     } finally { $c.Dispose(); $ep=$null; $msg=$null; $b=$null }
   } else {
     App @('/show','addurl')
     Keys $old; Keys '{ENTER}'
     $start=Wait-For { Named 'بدء التنزيل' } 10
     if (!$start) { $start=Named 'Start Download' }
     if ($start) { Click-Element $start | Out-Null } else { Keys '{ENTER}' }
   }
   Need (Wait-For { (Item 'big.bin').downloaded -ge 128KB } 25) 'Partial payload saved from original address'
   $id=(Item 'big.bin').id
   Run-SdmCli @('pause',[string]$id)
   Need (Wait-For { (Item 'big.bin').status -eq 'Stopped' } 12) 'Original download paused'
   Set-Content "$src\expired.txt" 'AAA'
   Run-SdmCli @('start',[string]$id)
   Need (Wait-For { (Item 'big.bin').status -eq 'Error' -and (Item 'big.bin').error -match '403' } 20) 'Original address rejected with HTTP 403'
   $partial=(Item 'big.bin').downloaded
   Need ($partial -gt 0) 'Partial byte count survived original link expiry'
   Activate $app; Keys '{ESC}'; Keys '{ESC}'
   App @('/show','context')
   Snap "$Mode-context"
   $entry=Wait-For { Named 'تحديث عنوان التنزيل' } 8
   if (!$entry) { $entry=Named 'Refresh download address' }
   if (!$entry -or !(Click-Element $entry)) {
      Need ([Windows.Forms.Screen]::PrimaryScreen.Bounds.Width -eq 1024 -and [Windows.Forms.Screen]::PrimaryScreen.Bounds.Height -eq 768) 'Expected desktop size for the menu position fallback'
      Click-Point 356 203
   }
   Start-Sleep -Seconds 2
   Snap "$Mode-properties"
   $opened=Wait-For { (Test-Path $env:SDM_OPEN_LOG) -and ((Get-Content $env:SDM_OPEN_LOG) -contains $source) } 6
   Need (([bool]$opened) -eq ($Mode -eq 'refresh-captured')) 'Source page open request matches the origin type'
   Get-Process msedge,msedgewebview2,firefox,chrome -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
   function AddressField {
     $rootUi=[System.Windows.Automation.AutomationElement]::RootElement
     $cond=[System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::Edit)
     foreach($el in $rootUi.FindAll([System.Windows.Automation.TreeScope]::Descendants,$cond)) {
       if ($el.Current.ProcessId -ne $app.Id) {continue}
       try { $v=$el.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern).Current; if (($v.Value -replace '[\u2066-\u2069]','') -eq $old -and !$v.IsReadOnly) {return $el} } catch {}
     }
   }
   $field=Wait-For {AddressField} 12
   if (!$field) { Activate $app; $field=Wait-For { AddressField } 4 }
   Need ($null -ne $field -and (Click-Element $field)) 'File Properties had an editable original address'
   Keys '^a'; Keys $new; Snap "$Mode-address-replaced"
   $ok=Named 'موافق'
   if (!$ok) { $ok=Named 'OK' }
   if (!$ok -or !(Click-Element $ok)) { Keys '{ENTER}' }
   Need (Wait-For { (Item 'big.bin').url -eq $new } 10) 'Manual new URL saved for the same download'
   Run-SdmCli @('start',[string]$id)
   Need (Wait-For { (Item 'big.bin').downloaded -gt $partial } 22) 'Download passed the saved byte count on replacement address'
   $range=Wait-For { (Test-Path "$src\access.log") -and (Select-String -Quiet -Path "$src\access.log" -Pattern 'GET /tok/BBB/big.bin range=bytes=[1-9][0-9]*-') } 12
   Need $range 'Replacement request used a nonzero HTTP Range'
   Need (Wait-For { (Item 'big.bin').status -eq 'Complete' } 62) 'Replacement download completed'
   Snap "$Mode-completed"
   Need ((Get-FileHash (Item 'big.bin').path).Hash -eq (Get-FileHash "$src\big.bin").Hash) 'Finished file SHA256 matches test payload'
   return
 }
 if ($Mode -eq 'pairing') {
   $links=Invoke-RestMethod 'https://googlechromelabs.github.io/chrome-for-testing/last-known-good-versions-with-downloads.json'
   $url=($links.channels.Stable.downloads.chrome | Where-Object platform -eq 'win64').url
   if ($url -notmatch '^https://storage\.googleapis\.com/chrome-for-testing-public/') { throw 'Unexpected Chrome for Testing download source' }
   Invoke-WebRequest $url -OutFile "$root\chrome.zip"
   Expand-Archive "$root\chrome.zip" -DestinationPath "$root\chrome"
   $chrome=(Get-ChildItem "$root\chrome" -Recurse -Filter chrome.exe | Select-Object -First 1).FullName
   Need (Test-Path $chrome) 'Chrome for Testing is available'
   $pair=(& $cli pair | Out-String)
   $m=[regex]::Match($pair,'enter the code ([0-9]{4}) ([0-9]{4})')
   Need ($m.Success) 'Installed app generated a one-time pairing code'
   $env:SDM_REVIEW_PAIR_CODE=$m.Groups[1].Value+$m.Groups[2].Value
   $pair=$null; $m=$null
   try { & node "$PSScriptRoot\review-browser-pair.mjs" --url 'https://127.0.0.1:18464/' --download 'http://127.0.0.1:8132/pair-proof.bin' --browser $chrome --out $Shots --extension "$env:LOCALAPPDATA\Programs\SDM\extension\chromium"; Need ($LASTEXITCODE -eq 0) 'Browser extension paired and forwarded the local download' } finally { Remove-Item Env:SDM_REVIEW_PAIR_CODE -ErrorAction SilentlyContinue }
   Need (Wait-For { $s=Catalog; if ($s){ @($s.downloads | Where-Object url -eq 'http://127.0.0.1:8132/pair-proof.bin').Count -eq 1 } } 30) 'Installed app lists exactly one browser-forwarded test download'
   Need (Test-Path (Join-Path $env:SDM_DATA_DIR 'remote\devices.json')) 'Installed app wrote its paired device record'
   Show 'browser-paired-device-list' 'options:remote'
   return
 }
 if ($Mode -eq 'dialogs') {
   Show 'about-ar' 'about'
   Show 'check-update-local-fixture-ar' 'updates'
   foreach ($entry in @(@('batch-ar','batch'),@('link-grabber-sample-ar','grabber'),@('rss-feeds-ar','rss'),@('rss-rules-ar','rss:rules'),@('category-properties-ar','category:music'),@('speed-limiter-ar','speedlimit'),@('shortcuts-ar','shortcuts'),@('video-page-ar','video-page'),@('gallery-ar','gallery'),@('tell-friend-ar','tell-friend'))) { Show $entry[0] $entry[1] }
   App @('/d','http://127.0.0.1:8130/files/pair-proof.bin','/p',('"'+$dest+'"'),'/n')
   Need (Wait-For { (Item 'pair-proof.bin').status -eq 'Complete' } 20) 'Downloaded a synthetic fixture for item dialogs'
   Keys '{ESC}'; Keys '{ESC}'
   foreach ($entry in @(@('file-properties-ar','properties'),@('item-context-ar','context'),@('checksum-ar','checksum'),@('move-rename-ar','move-rename'),@('delete-confirmation-ar','delete'))) { Show $entry[0] $entry[1] }
   App @('/show','about')
   $support=Named 'ادعم منزّل سودان'
   if (!$support) { $support=Named 'Support SDM' }
   if ($support -and (Click-Element $support)) {
     $opened=Wait-For { (Test-Path $env:SDM_OPEN_LOG) -and ((Get-Content $env:SDM_OPEN_LOG) -contains 'https://ko-fi.com/almoatn') } 8
     Write-Host "Support destination observed: $([bool]$opened)"
   } else { Write-Host 'Support action unverified: translated control not found through UI Automation' }
   Get-Process msedge,msedgewebview2 -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
   Activate $app; Keys '{ESC}'
   return
 }
 function Start-Test($n) { App @('/d',"http://127.0.0.1:8130/slow/$n.bin",'/p',('"'+$dest+'"'),'/n') }
 Start-Test 'big'
 Need (Wait-For { $i=Item 'big.bin'; $i.status -eq 'Downloading' -and $i.downloaded -gt 0 } 20) 'Arabic progress: bytes arriving'
 Snap 'arabic-progress-active'
 $i=Item 'big.bin'; Run-SdmCli @('pause',[string]$i.id)
 Need (Wait-For { (Item 'big.bin').status -eq 'Stopped' } 20) 'Arabic progress: actual pause'
 $partial=(Item 'big.bin').downloaded
 App @('/show','progress'); Snap 'arabic-progress-paused'
 Run-SdmCli @('start',[string]$i.id)
 Need (Wait-For { (Item 'big.bin').downloaded -gt $partial } 20) 'Arabic progress: resumed past the saved byte count'
 App @('/show','progress'); Snap 'arabic-progress-resumed'
 Need (Wait-For { (Item 'big.bin').status -eq 'Complete' } 110) 'Arabic progress: completed'
 Snap 'arabic-progress-completed'
 Need ((Get-FileHash (Item 'big.bin').path).Hash -eq (Get-FileHash "$src\big.bin").Hash) 'Completed file SHA256 matches the local fixture'
 Activate $app; Keys '{ESC}'; Keys '{ESC}'
 Start-Test 'big'; Snap 'arabic-duplicate-prompt'
 $duplicateShown=([ReviewUI]::Title() -match 'رابط تنزيل مكرر|Duplicate download link')
 Write-Host "Duplicate foreground confirmed by title: $duplicateShown"
 Keys '{ESC}'
 Need (@((Catalog).downloads | Where-Object file -eq 'big.bin').Count -eq 1) 'Duplicate was dismissed without creating a second row'
 $previous=Item 'big.bin'; Run-SdmCli @('remove',[string]$previous.id)
 Remove-Item -LiteralPath "$dest\big.bin" -ErrorAction SilentlyContinue
 foreach ($n in 'big','second','third') { Start-Test $n }
 Need (Wait-For { $s=Catalog; if ($s){ @($s.downloads | Where-Object { $_.status -eq 'Downloading' -and $_.downloaded -gt 0 -and $_.file -match '^(big|second|third)\.bin$' }).Count -eq 3 } } 22) 'All three distinct downloads received bytes concurrently'
 Snap 'arabic-three-concurrent'
 Need (Wait-For { $s=Catalog; if ($s){ @($s.downloads | Where-Object { $_.status -eq 'Complete' -and $_.file -match '^(big|second|third)\.bin$' }).Count -eq 3 } } 110) 'All three downloads completed'
 foreach($n in 'big','second','third') { Need ((Get-FileHash (Item "$n.bin").path).Hash -eq (Get-FileHash "$src\$n.bin").Hash) "Concurrent fixture $n matches SHA256" }
} finally {
 Stop-Process -Id $serve.Id,$web.Id -Force -ErrorAction SilentlyContinue
 Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
}
