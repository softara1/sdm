param([string]$Setup,[string]$Out='capture')
. "$PSScriptRoot\cap.ps1"
New-Item -ItemType Directory -Force $Out | Out-Null
$full=(Resolve-Path $Out).Path
$ws = New-Object -ComObject WScript.Shell
function L($m){ $m | Tee-Object -Append "$full\take.log" }
L "build sha256 $((Get-FileHash $Setup).Hash)"; L "screen $(Cap-Screen)"
$srv='C:\capsrv'; Remove-Item $srv -Recurse -Force -ErrorAction SilentlyContinue; Make-Media $srv
Start-Process python -ArgumentList "$PSScriptRoot\cap-srv.py",$srv -WindowStyle Hidden
Start-Process pwsh -ArgumentList '-NoProfile','-File',"$PSScriptRoot\cap-cursor.ps1" -WindowStyle Hidden
Start-Sleep -Seconds 3; Hide-Term
L (Prep-Desktop | Out-String)
Start-Sleep -Seconds 3
Snap "$full\desktop_clean.png"
$app = Join-Path $env:LOCALAPPDATA 'Programs\SDM'
$env:SDM_DATA_DIR = Join-Path $env:RUNNER_TEMP 'data-cap'
# scene 01: silent install
Rec-Start "$full\scene_01_install.mp4" 60
Snap "$full\scene_01_before.png"
Cur-Move 900 500 500
Start-Process $Setup -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART' -Wait
L "installed: $(Test-Path "$app\sdm.exe")"
Start-Process explorer.exe $app; Start-Sleep -Seconds 4; Cur-Move 700 400 600; Start-Sleep -Seconds 3
Snap "$full\scene_01_after.png"
Get-Process explorer | ? { $_.MainWindowTitle } | Out-Null
Rec-Stop
# scene 02: first run + auto folders
Get-Process explorer | ? { $_.MainWindowTitle -like '*SDM*' } | % { $_.CloseMainWindow() | Out-Null }
Rec-Start "$full\scene_02_firstrun.mp4" 60
$p = Start-Process "$app\sdm.exe" -PassThru; Start-Sleep -Seconds 8; Hide-Term
[CapU]::MoveWindow($p.MainWindowHandle,60,40,1500,900,$true) | Out-Null; Start-Sleep -Seconds 2
Snap "$full\scene_02_firstlaunch.png"
L (Dump-App $p.Id 'first run' | Out-String)
$null = UIAClickName 'Not now'; Start-Sleep -Seconds 2
Snap "$full\scene_02_main.png"
Start-Process explorer.exe (Join-Path $env:USERPROFILE 'Downloads'); Start-Sleep -Seconds 5
Snap "$full\scene_02_folders.png"
Cur-Move 400 300 700; Start-Sleep -Seconds 3
Rec-Stop
L (Dump-Ui 'after folders' | Out-String)
Get-ChildItem (Join-Path $env:USERPROFILE 'Downloads') | % { L "Downloads: $($_.Name)" }
Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force

# interface-size scaling test (View menu): dump names, then try 125/150
$p = Start-Process "$app\sdm.exe" -PassThru; Start-Sleep -Seconds 8; Hide-Term
[CapU]::MoveWindow($p.MainWindowHandle,60,40,1500,900,$true) | Out-Null; $null = UIAClickName 'Not now'; Start-Sleep 2
$null = UIAClickName 'View'; Start-Sleep 1; L (Dump-Ui 'view menu' | Out-String); L (Dump-App $p.Id 'view menu' | Out-String); Snap "$full\view_menu.png"
$null = UIAClickName 'Interface size'; Start-Sleep 1; Snap "$full\view_size.png"; L (Dump-Ui 'size menu' | Out-String)
foreach($z in '125%','150%'){ $ok = UIAClickName $z; L "click $z -> $ok"; Start-Sleep 4; Snap "$full\scale_$($z.TrimEnd('%')).png"; if($ok){ $null = UIAClickName 'View'; Start-Sleep 1; $null = UIAClickName 'Interface size'; Start-Sleep 1 } }
Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force
