param([string]$Exe,[string]$Cli,[string]$Pre,[string]$Out='capture')
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
Add-Type -TypeDefinition @'
using System; using System.Runtime.InteropServices;
public class WinApi { [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int c);
 [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y);
 [DllImport("user32.dll")] public static extern void mouse_event(int f,int x,int y,int d,int e); }
'@
New-Item -ItemType Directory -Force $Out | Out-Null
$ws = New-Object -ComObject WScript.Shell
$script:p = $null
function Click($x,$y){ [WinApi]::SetCursorPos($x,$y) | Out-Null; Start-Sleep -Milliseconds 300; [WinApi]::mouse_event(2,0,0,0,0); Start-Sleep -Milliseconds 100; [WinApi]::mouse_event(4,0,0,0,0); Start-Sleep -Seconds 1 }
function Hide-Term { Get-Process msedge,msedgewebview2 -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Get-Process WindowsTerminal,OpenConsole -ErrorAction SilentlyContinue | ForEach-Object { if ($_.MainWindowHandle -ne 0) { [WinApi]::ShowWindow($_.MainWindowHandle, 6) | Out-Null } } }
function KillApp { Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.ProcessName -match '^(sdm|munazzil|misterdownloadmanager|mdm)' } | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 2 }
function Snap($n){ Hide-Term; Start-Sleep -Milliseconds 700; $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save("$Out/$Pre-$n.png"); $g.Dispose(); $im.Dispose() }
function Start-App { $script:p = Start-Process -FilePath $Exe -PassThru; Start-Sleep -Seconds 8; Hide-Term; $ws.AppActivate($script:p.Id) | Out-Null; Start-Sleep -Seconds 1 }
$lang = if ($Pre -like '*ar') { 'ar' } else { 'en' }
$data = Join-Path $env:RUNNER_TEMP "data-$Pre"
Remove-Item $data -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory -Force $data | Out-Null
$env:SDM_DATA_DIR = $data
KillApp
function Patch($c){ foreach ($f in Get-ChildItem $data -Recurse -File -Filter *.json) { $t = Get-Content $f.FullName -Raw
    if ($t -match '"language_asked"') { $j = $t | ConvertFrom-Json
      foreach ($k in $c.Keys) { $j.settings | Add-Member -NotePropertyName $k -NotePropertyValue $c[$k] -Force }
      $j | ConvertTo-Json -Depth 50 | Set-Content $f.FullName -Encoding UTF8 } } }
# first start: write settings, then dismiss the browser offer once with "Don't ask again"
Start-App; Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 3
Patch @{ language=$lang; language_asked=$true; always_dark=$false; dark_mode_support=$false }
Start-App
Snap 'offer'
if ($lang -eq 'ar') { Click 473 551 } else { Click 629 551 }
Snap 'after-offer'
Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue; KillApp
foreach ($mode in @('light','dark')) {
  $on = ($mode -eq 'dark')
  Patch @{ always_dark=$on; dark_mode_support=$on }
  Start-App
  Snap "empty-$mode"
  & $Exe /show about; Start-Sleep -Seconds 4
  Snap "about-$mode"
  Stop-Process -Id $script:p.Id -Force -ErrorAction SilentlyContinue; KillApp
}
(Get-Item $Exe).Length | Out-File "$Out/$Pre-exe-size.txt"
