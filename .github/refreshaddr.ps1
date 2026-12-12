param([string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing,UIAutomationClient,UIAutomationTypes
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class W { [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr h,int x,int y,int w,int ht,bool r); [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h,int c); [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y); [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint dx,uint dy,uint d,UIntPtr e); }'
New-Item -ItemType Directory -Force $Out | Out-Null
$ws = New-Object -ComObject WScript.Shell
$script:log = @(); $script:res = @()
function I($v){ if ([double]::IsInfinity($v) -or [double]::IsNaN($v)) { 0 } else { [int]$v } }
function Log($m) { $script:log += $m; "$m" }
function Res($n,$ok,$d){ $script:res += [pscustomobject]@{test=$n;result=$(if($ok){'PASS'}else{'FAIL'});detail="$d"}; Log "$(if($ok){'PASS'}else{'FAIL'}) $n $d" }
function Snap($n){ Prep; $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out\$n.png"); $g.Dispose(); $im.Dispose() }
function Click($x,$y){ [W]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; [W]::mouse_event(2,0,0,0,[UIntPtr]::Zero); [W]::mouse_event(4,0,0,0,[UIntPtr]::Zero) }
function RClick($x,$y){ [W]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; [W]::mouse_event(8,0,0,0,[UIntPtr]::Zero); [W]::mouse_event(16,0,0,0,[UIntPtr]::Zero) }
function Prep { Get-Process WindowsTerminal,OpenConsole,conhost,pwsh -ErrorAction SilentlyContinue | % { if ($_.MainWindowHandle -ne 0) { [W]::ShowWindow($_.MainWindowHandle,6) | Out-Null } }; try { $script:p.Refresh(); [W]::MoveWindow($script:p.MainWindowHandle,34,26,930,502,$true) | Out-Null; $ws.AppActivate($script:p.Id) | Out-Null } catch {}; Start-Sleep -Milliseconds 600 }
function KillApp { Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.ProcessName -match '^(sdm|mdm)' } | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 2 }
function Browsers { $o=@(); Get-CimInstance Win32_Process -ErrorAction SilentlyContinue | ? { $_.Name -match '^(msedge|chrome|firefox)\.exe$' } | % { if ($_.CommandLine -match 'page\.html') { $o += "$($_.Name): $($_.CommandLine)" } }; $o }
function KillBrowsers { Get-Process firefox,chrome,msedge,msedgewebview2 -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue }
function Windows($tag) {
  $root=[System.Windows.Automation.AutomationElement]::RootElement; $o=@()
  foreach ($e in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)) { if ($e.Current.ProcessId -eq $script:p.Id) { $r=$e.Current.BoundingRectangle; $o += "'$($e.Current.Name)' [$(I $r.X),$(I $r.Y) $(I $r.Width)x$(I $r.Height)]" } }
  Log "windows $tag : $($o -join ' | ')"; $o
}
function DumpUi($tag) {
  $root=[System.Windows.Automation.AutomationElement]::RootElement; $n=0
  foreach ($w in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)) { if ($w.Current.ProcessId -eq $script:p.Id) {
    foreach ($e in $w.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)) { if ($n++ -lt 150) { $r=$e.Current.BoundingRectangle; $v=''; try { $v=$e.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern).Current.Value } catch {}; Log ("ui[$tag] $($e.Current.ControlType.ProgrammaticName) '$($e.Current.Name)' val='$v' [$(I $r.X),$(I $r.Y) $(I $r.Width)x$(I $r.Height)]") } } } }
}
function FindName($name) { $root=[System.Windows.Automation.AutomationElement]::RootElement; $root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$name))) }
function PressLow($name) { $root=[System.Windows.Automation.AutomationElement]::RootElement; $best=$null; foreach ($e in $root.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$name)))) { $r=$e.Current.BoundingRectangle; if ($r.Width -gt 20 -and $r.Y -gt 0 -and ($best -eq $null -or $r.Y -gt $best.Y)) { $best=$r } }; if (-not $best) { return $false }; Click (I ($best.X+$best.Width/2)) (I ($best.Y+$best.Height/2)); $true }
function PressName($name) { $b = FindName $name; if (-not $b) { return $false }; $r=$b.Current.BoundingRectangle; Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); $true }
function Dismiss { foreach ($n in @('Not now')) { $c=[System.Windows.Automation.AutomationElement]::RootElement.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$n))); $best=$null; foreach($e in $c){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 30 -and $r.Height -gt 12 -and $r.Y -gt 0 -and ($best -eq $null -or $r.Y -gt $best.Y)){ $best=$r } }; if($best){ Log "dismiss at $($best.X),$($best.Y)"; Click ([int]($best.X+$best.Width/2)) ([int]($best.Y+$best.Height/2)); Start-Sleep -Seconds 2 } } }
# ---- install the PUBLISHED 1.0.1 ----
Invoke-WebRequest https://github.com/softara1/sdm/releases/download/v1.0.1/SDM-1.0.1-setup.exe -OutFile "$env:RUNNER_TEMP\SDM-1.0.1-setup.exe"
$inst = Start-Process "$env:RUNNER_TEMP\SDM-1.0.1-setup.exe" -ArgumentList '/CURRENTUSER','/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART' -Wait -PassThru
$app = "$env:LOCALAPPDATA\Programs\SDM"
$vi = (Get-Item "$app\sdm.exe").VersionInfo
Res 'Published 1.0.1 installed' ($inst.ExitCode -eq 0 -and $vi.FileVersion -like '1.0.1*') "exit $($inst.ExitCode) file version $($vi.FileVersion) product $($vi.ProductName)"
Log ("sha256 installer: " + (Get-FileHash "$env:RUNNER_TEMP\SDM-1.0.1-setup.exe").Hash)
$Exe = "$app\sdm.exe"; $Cli = "$app\sdm-cli.exe"
# ---- server ----
$srv = 'C:\rf'; Remove-Item $srv -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory -Force $srv | Out-Null
$rng = New-Object System.Random 7; $b = New-Object byte[] 1MB; $fs=[IO.File]::OpenWrite("$srv\big.bin"); 1..40 | % { $rng.NextBytes($b); $fs.Write($b,0,$b.Length) }; $fs.Close()
$hashSrc = (Get-FileHash "$srv\big.bin").Hash
$py = Start-Process python -ArgumentList "$PSScriptRoot\httpsrv2.py",$srv -PassThru -WindowStyle Hidden
Start-Sleep -Seconds 3
New-ItemProperty -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' -Name HideFirstRunExperience -Value 1 -PropertyType DWord -Force -ErrorAction SilentlyContinue | Out-Null
if (-not (Test-Path 'HKLM:\SOFTWARE\Policies\Microsoft\Edge')) { New-Item -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' -Force | Out-Null; New-ItemProperty -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' -Name HideFirstRunExperience -Value 1 -PropertyType DWord -Force | Out-Null }
function StatusJson { $o = & $Cli status 2>&1 | Out-String; try { $o | ConvertFrom-Json } catch { Log "status raw: $o"; $null } }
function Items { $s = StatusJson; if ($s) { @($s.downloads) } else { @() } }
function SetLang {
  foreach ($f in Get-ChildItem $script:data -Recurse -File -Filter *.json) { $t = Get-Content $f.FullName -Raw
    if ($t -match '"language_asked"') { $j = $t | ConvertFrom-Json
      $j.settings | Add-Member -NotePropertyName language -NotePropertyValue 'en' -Force
      $j.settings | Add-Member -NotePropertyName language_asked -NotePropertyValue $true -Force
      $j | ConvertTo-Json -Depth 50 | Set-Content $f.FullName -Encoding UTF8 } }
}
function Fresh($label) {
  KillApp; KillBrowsers
  $script:data = Join-Path $env:RUNNER_TEMP "data-$label"; Remove-Item $script:data -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory -Force $script:data | Out-Null
  $env:SDM_DATA_DIR = $script:data
  $script:p = Start-Process -FilePath $Exe -PassThru; Start-Sleep -Seconds 8; Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 3
  SetLang
  $script:p = Start-Process -FilePath $Exe -PassThru; Start-Sleep -Seconds 8
  $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1; Dismiss
  $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1
  try { $script:p.Refresh(); [W]::MoveWindow($script:p.MainWindowHandle,34,26,930,502,$true) | Out-Null } catch {}
  & $Cli api on 2>&1 | Out-Null; Start-Sleep -Seconds 2
}
function IpcAdd($url,$referer) {
  $ep = Get-Content (Join-Path $script:data 'ipc.json') -Raw | ConvertFrom-Json
  $c = New-Object System.Net.Sockets.TcpClient('127.0.0.1',[int]$ep.port); $s = $c.GetStream()
  $cmd = @{ token=$ep.token; url=$url; silent=$true; user_agent='Mozilla/5.0 (test browser)' }
  if ($referer) { $cmd.referer = $referer }
  $line = ($cmd | ConvertTo-Json -Compress) + "`n"; $by = [Text.Encoding]::UTF8.GetBytes($line); $s.Write($by,0,$by.Length); $s.Flush()
  $s.ReadTimeout = 5000; try { $buf = New-Object byte[] 2048; $n = $s.Read($buf,0,2048); Log ("ipc reply: " + [Text.Encoding]::UTF8.GetString($buf,0,$n).Trim()) } catch { Log "ipc no reply" }
  $c.Close()
}
function PasteAdd($url) {
  Set-Clipboard -Value $url
  $b = FindName 'Add URL'; if ($b) { $r=$b.Current.BoundingRectangle; Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)) } else { Click 66 105 }
  Start-Sleep -Seconds 3; Snap "$($script:label)-add-dialog"; $ws.SendKeys('{ENTER}'); Start-Sleep -Seconds 4
  Snap "$($script:label)-add-dialog2"
  if (-not (PressName 'Start Download')) { $ws.SendKeys('{ENTER}') }; Start-Sleep -Seconds 4
}
function CloseProgress { Prep; foreach ($i in 1..3) { $ws.SendKeys('{ESC}'); Start-Sleep -Milliseconds 700 } }
function Case($label,$mode) {
  $script:label = $label
  Log "=== CASE $label ($mode) ==="
  Remove-Item "$srv\expired.txt","$srv\access.log" -ErrorAction SilentlyContinue
  Get-ChildItem "$env:USERPROFILE\Downloads" -Recurse -Filter 'big*' -ErrorAction SilentlyContinue | Remove-Item -Force -ErrorAction SilentlyContinue
  Fresh $label
  $u1 = "http://127.0.0.1:8130/tok/AAA/big.bin"; $u2 = "http://127.0.0.1:8130/tok/BBB/big.bin"
  if ($mode -eq 'pasted') { PasteAdd $u1 } else { IpcAdd $u1 'http://127.0.0.1:8130/page.html'; Start-Sleep -Seconds 5 }
  CloseProgress; Start-Sleep -Seconds 3; Log ("items after add: " + @(Items).Count); Snap "$label-01-downloading"; Windows 'downloading' | Out-Null
  $it = @(Items); Res "$label : download started" ($it.Count -ge 1) "$($it.Count) item(s), status=$($it[0].status) downloaded=$($it[0].downloaded)"
  if ($it.Count -lt 1) { return }
  $id = $it[0].id
  & $Cli pause $id 2>&1 | Out-Null; Start-Sleep -Seconds 3
  Add-Content "$srv\expired.txt" 'AAA'
  & $Cli start $id 2>&1 | Out-Null; Start-Sleep -Seconds 6
  $it = @(Items); $d0 = [double]$it[0].downloaded
  Log "after expiry + resume: status=$($it[0].status) downloaded=$d0 error=$($it[0].error)"
  & $Cli pause $id 2>&1 | Out-Null; Start-Sleep -Seconds 2
  CloseProgress; Snap "$label-02-stopped"; Windows 'stopped' | Out-Null
  $it = @(Items); Log "stopped: status=$($it[0].status) downloaded=$($it[0].downloaded)"
  # ---- right-click the row -> Refresh download address ----
  KillBrowsers
  $found = $false
  foreach ($pt in @(@(215,184),@(260,184),@(215,190))) {
    Prep; RClick $pt[0] $pt[1]; Start-Sleep -Seconds 2; Snap "$label-03-menu"
    if (PressName 'Refresh download address') { $found = $true; Log "menu item clicked via UIA (row click at $($pt -join ','))"; break }
    DumpUi "menu-$($pt -join '_')"; $ws.SendKeys('{ESC}'); Start-Sleep -Seconds 1
  }
  Res "$label : context menu shows 'Refresh download address'" $found ''
  if (-not $found) { return }
  Start-Sleep -Seconds 5
  $br = @(Browsers); Log "browser windows with the source page: $($br -join ' ## ')"
  Snap "$label-04-after-refresh-click"; $w = @(Windows 'after refresh'); DumpUi 'after-refresh'
  $props = [bool](FindName 'File Properties') -or (($w | ? { $_ -match 'Properties' }).Count -gt 0); Log "File Properties title found via UIA: $props" 
  Res "$label : a Properties dialog opens" $props ($w -join ' | ')
  if ($mode -eq 'captured') { Res "$label : source page opened in the browser" ($br.Count -gt 0) ($br -join ' ## ') } else { Log "pasted: no source page expected (no referer)" }
  # ---- replace the address by hand ----
  $edit = $null; $root=[System.Windows.Automation.AutomationElement]::RootElement
  foreach ($e in $root.FindAll('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::Edit)))) {
    $v=''; try { $v=$e.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern).Current.Value } catch {}
    if ($v -match '127\.0\.0\.1:8130/tok/AAA') { $edit = $e; Log "address field found, readonly=$($e.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern).Current.IsReadOnly)" } }
  if ($edit) { $r=$edit.Current.BoundingRectangle; Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)) } else { Log 'address field not found via UIA; trying a click where the Address box is in the dialog'; }
  Start-Sleep -Milliseconds 500
  $ws.SendKeys('^a'); Start-Sleep -Milliseconds 300; $ws.SendKeys($u2); Start-Sleep -Seconds 1
  Snap "$label-05-address-typed"
  if (-not (PressLow 'OK')) { $ws.SendKeys('{ENTER}') }; Start-Sleep -Seconds 3
  Snap "$label-06-after-ok"; Windows 'after ok' | Out-Null
  $it = @(Items); Log "after OK: status=$($it[0].status) url=$($it[0].url)"
  Res "$label : new address is saved in the list" ("$($it[0].url)" -match 'tok/BBB') "url=$($it[0].url)"
  & $Cli start $id 2>&1 | Out-Null; Start-Sleep -Seconds 8; Snap "$label-07-resumed"
  $it = @(Items); $d1 = [double]$it[0].downloaded
  Res "$label : download resumes from the new address (bytes grow)" ($d1 -gt $d0) "bytes $d0 -> $d1 status=$($it[0].status)"
  $t=0; while ($t -lt 150) { Start-Sleep -Seconds 5; $t+=5; $it=@(Items); if ("$($it[0].status)" -match 'omplete|inish|done') { break } }
  Snap "$label-08-final"; $it = @(Items)
  $f = Get-ChildItem "$env:USERPROFILE\Downloads" -Recurse -Filter 'big*' -ErrorAction SilentlyContinue | select -First 1
  $okh = $f -and ((Get-FileHash $f.FullName).Hash -eq $hashSrc)
  Res "$label : finishes and the file is byte-identical to the source" ($okh -and "$($it[0].status)" -match 'omplete|inish|done') "status=$($it[0].status) file=$($f.FullName)"
  Get-Content "$srv\access.log" -ErrorAction SilentlyContinue | % { Log "server: $_" }
}
Case 'pasted' 'pasted'
Case 'captured' 'captured'
KillApp; KillBrowsers; Stop-Process -Id $py.Id -Force -ErrorAction SilentlyContinue
$script:log | Out-File "$Out\log.txt"
$script:res | ConvertTo-Json | Out-File "$Out\result.json"
($script:res | % { "| $($_.test) | $($_.result) | $($_.detail -replace '\|','/') |" }) -join "`n" | Out-File "$Out\result.md"
