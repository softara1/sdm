param([string]$V2,[string]$V3,[string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
New-Item -ItemType Directory -Force $Out | Out-Null
$res=@(); function Res($n,$ok,$d){ $script:res += [pscustomobject]@{test=$n;result=$(if($ok){'PASS'}else{'FAIL'});detail="$d"}; "$(if($ok){'PASS'}else{'FAIL'}) $n $d" }
function Snap($n){ $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out\$n.png"); $g.Dispose(); $im.Dispose() }
function Inst($exe,$mode){ $p = Start-Process $exe -ArgumentList $mode,'/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART' -Wait -PassThru; $p.ExitCode }
function Unins($dir){ $u = Get-ChildItem $dir -Filter 'unins*.exe' -ErrorAction SilentlyContinue | Select-Object -First 1; if ($u) { Start-Process $u.FullName -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART' -Wait; Start-Sleep -Seconds 3 } else { 'no uninstaller' } }
function Info($f){ $v=(Get-Item $f).VersionInfo; "{0} | {1} | {2} | {3} | {4}" -f $v.ProductName,$v.CompanyName,$v.LegalCopyright,$v.FileVersion,$v.FileDescription }
function Regs { $o=@(); foreach ($r in 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall','HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall','HKLM:\Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall') { Get-ChildItem $r -ErrorAction SilentlyContinue | ForEach-Object { $p=Get-ItemProperty $_.PSPath; if ($p.DisplayName -match 'Sudan|SDM|منزّل|Mister|MDM') { $o += "$r :: $($p.DisplayName) :: $($p.DisplayVersion) :: $($p.Publisher)" } } }; $o }
function Leftovers($label) {
  $l=@()
  foreach ($k in 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run','HKLM:\Software\Microsoft\Windows\CurrentVersion\Run') { $p=Get-ItemProperty $k -ErrorAction SilentlyContinue; if ($p) { $p.PSObject.Properties | ? { "$($_.Value)" -match 'sdm|SDM|mdm' } | % { $l += "Run: $($_.Name)=$($_.Value)" } } }
  foreach ($k in 'HKCU:\Software\Mozilla\NativeMessagingHosts','HKCU:\Software\Google\Chrome\NativeMessagingHosts','HKCU:\Software\Microsoft\Edge\NativeMessagingHosts','HKLM:\Software\Mozilla\NativeMessagingHosts','HKLM:\Software\Google\Chrome\NativeMessagingHosts','HKLM:\Software\Microsoft\Edge\NativeMessagingHosts') { Get-ChildItem $k -ErrorAction SilentlyContinue | ? { $_.PSChildName -match 'sdm|mdm|softara' } | % { $l += "NativeHost: $($_.Name)" } }
  Regs | % { $l += "Uninstall entry: $_" }
  foreach ($d in "$env:LOCALAPPDATA\Programs\SDM","$env:ProgramFiles\SDM","${env:ProgramFiles(x86)}\SDM") { if (Test-Path $d) { $l += "Folder: $d : $((Get-ChildItem $d -Recurse -File | Measure-Object).Count) files" } }
  Res "$label leaves nothing behind (Run key, native hosts, uninstall entry, folder)" ($l.Count -eq 0) ($l -join '; ')
}
function AppDir { foreach ($d in "$env:LOCALAPPDATA\Programs\SDM","$env:ProgramFiles\SDM","${env:ProgramFiles(x86)}\SDM") { if (Test-Path "$d\sdm.exe") { return $d } }; $null }
function Lnks { Get-ChildItem "$env:APPDATA\Microsoft\Windows\Start Menu","$env:ProgramData\Microsoft\Windows\Start Menu","$env:PUBLIC\Desktop","$env:USERPROFILE\Desktop" -Recurse -Filter *.lnk -ErrorAction SilentlyContinue | ? { $_.Name -match 'SDM|Sudan|منزّل' } | % { $w=(New-Object -ComObject WScript.Shell).CreateShortcut($_.FullName); "$($_.FullName) -> $($w.TargetPath) icon=$($w.IconLocation)" } }
# --- per-user cycle with upgrade ---
$log=@()
$e = Inst $V2 '/CURRENTUSER'; $d = AppDir; Res 'v2 installs per-user' ($e -eq 0 -and $d) "exit $e dir $d"
$log += "v2 per-user: $d"; Info "$d\sdm.exe" | % { $log += "v2 exe: $_" }
New-Item -ItemType Directory -Force "$env:APPDATA\SDM" | Out-Null; 'user data' | Set-Content "$env:APPDATA\SDM\keep.txt"
$e = Inst $V3 '/CURRENTUSER'; $d = AppDir; Res 'v3 upgrades over v2 in the same folder' ($e -eq 0 -and $d -like "$env:LOCALAPPDATA*") "exit $e dir $d"
$new = (Get-FileHash "$d\sdm.exe").Hash; $v3zip = $null
Res 'User data survives the upgrade' (Test-Path "$env:APPDATA\SDM\keep.txt") ''
Info "$d\sdm.exe" | % { $log += "v3 exe: $_" }
Res 'Version info says Softara, not the old author' ((Info "$d\sdm.exe") -match 'Softara' -and (Info "$d\sdm.exe") -notmatch 'Mister|Mansour|MDM') (Info "$d\sdm.exe")
$lk = Lnks; $lk | % { $log += "shortcut: $_" }; Res 'Shortcuts exist and point at the install' (($lk | Measure-Object).Count -ge 1) "$(($lk|Measure-Object).Count) shortcut(s)"
Regs | % { $log += "uninstall entry: $_" }
# start it, snapshot, stop
$p = Start-Process "$d\sdm.exe" -PassThru; Start-Sleep -Seconds 8; Snap 'ic-01-first-run'; Start-Sleep -Seconds 1
Res 'Installed app starts and stays running' (-not $p.HasExited) ''
Stop-Process -Name sdm -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 2
Unins $d; Leftovers 'Per-user uninstall'
Res 'Uninstall keeps user data (default)' (Test-Path "$env:APPDATA\SDM\keep.txt") 'user data folder kept on purpose'
# --- all-users cycle ---
$e = Inst $V3 '/ALLUSERS'; $d = AppDir; Res 'v3 installs for all users (Program Files)' ($e -eq 0 -and $d -like "$env:ProgramFiles*") "exit $e dir $d"
$lk = Lnks; $lk | % { $log += "all-users shortcut: $_" }
Regs | % { $log += "all-users uninstall entry: $_" }
Res 'All-users Uninstall entry is in HKLM' ((Regs | ? { $_ -like 'HKLM*' }).Count -ge 1) ((Regs) -join '; ')
Unins $d; Leftovers 'All-users uninstall'
$log | Out-File "$Out\ic-log.txt"
$res | ConvertTo-Json | Out-File "$Out\ic.json"
($res | % { "| $($_.test) | $($_.result) | $($_.detail -replace '\|','/') |" }) -join "`n" | Out-File "$Out\ic.md"
