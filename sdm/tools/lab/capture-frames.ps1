# Records the primary screen to numbered frames while a lab script runs, so the run can be
# assembled into the live-test video the owner asks for with every release candidate.
# Started by the workflow before the lab script, stopped by dropping the stop file:
#
#   Start-Process pwsh -ArgumentList '-File','tools\lab\capture-frames.ps1','-Out',"$dir",'-StopFile',"$stop"
#   ... the lab script runs ...
#   New-Item $stop | Out-Null
#
#   capture-frames.ps1 -Out <folder> -StopFile <path> [-EveryMs 700]
param(
  [Parameter(Mandatory)][string]$Out,
  [Parameter(Mandatory)][string]$StopFile,
  [int]$EveryMs = 700
)
$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
New-Item -ItemType Directory -Force $Out | Out-Null
if (Test-Path $StopFile) { Remove-Item -Force $StopFile }
$i = 0
$b = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
while (-not (Test-Path $StopFile)) {
  $i++
  try {
    $im = New-Object System.Drawing.Bitmap($b.Width, $b.Height)
    $g = [System.Drawing.Graphics]::FromImage($im)
    $g.CopyFromScreen(0, 0, 0, 0, $im.Size)
    $im.Save((Join-Path $Out ("f-{0:d6}.png" -f $i)))
    $g.Dispose(); $im.Dispose()
  } catch { Start-Sleep -Milliseconds 200 }
  Start-Sleep -Milliseconds $EveryMs
}
Write-Host "capture-frames: $i frames in $Out"
