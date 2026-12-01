# Real OS mouse helper for the context-menu test.
# usage: winmouse.ps1 right X Y   |   winmouse.ps1 menuclick "<name fragment>" <out-dump-file>
param([string]$Mode,[string]$A,[string]$B,[string]$C)
$ErrorActionPreference='Stop'
Add-Type -TypeDefinition 'using System;using System.Runtime.InteropServices;public class M{[DllImport("user32.dll")]public static extern bool SetProcessDPIAware();[DllImport("user32.dll")]public static extern bool SetCursorPos(int x,int y);[DllImport("user32.dll")]public static extern void mouse_event(uint f,uint dx,uint dy,uint d,UIntPtr e);}'
[void][M]::SetProcessDPIAware()
function Press($left){ if($left){$d=2;$u=4}else{$d=8;$u=16}; [M]::mouse_event($d,0,0,0,[UIntPtr]::Zero); Start-Sleep -Milliseconds 120; [M]::mouse_event($u,0,0,0,[UIntPtr]::Zero) }
if($Mode -eq 'right'){
  [void][M]::SetCursorPos([int]$A-4,[int]$B-3); Start-Sleep -Milliseconds 250
  [void][M]::SetCursorPos([int]$A,[int]$B); Start-Sleep -Milliseconds 400
  Press $false
  'right-clicked at ' + $A + ',' + $B
  exit 0
}
if($Mode -eq 'menuclick'){
  Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes
  $root=[System.Windows.Automation.AutomationElement]::RootElement
  $found=$null; $names=@()
  $end=(Get-Date).AddSeconds(25)
  while(-not $found -and (Get-Date) -lt $end){
    $all=$root.FindAll([System.Windows.Automation.TreeScope]::Descendants,[System.Windows.Automation.Condition]::TrueCondition)
    $names=@()
    foreach($e in $all){ $n=$e.Current.Name; $t=$e.Current.ControlType.ProgrammaticName; $names += ($t+' | '+$n+' | '+$e.Current.ClassName); if($n -like "*$A*" -and ($t -match 'MenuItem' -or $e.Current.ClassName -match 'Menu')){ $found=$e; break } }
    if(-not $found){ Start-Sleep -Milliseconds 500 }
  }
  $names | Out-File $B
  Add-Type -AssemblyName System.Drawing, System.Windows.Forms
  $sc=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($sc.Width,$sc.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save($B+'.png'); $g.Dispose(); $im.Dispose()
  if(-not $found){ 'menu item not found' ; exit 2 }
  $r=$found.Current.BoundingRectangle
  $x=[int]($r.Left+$r.Width/2); $y=[int]($r.Top+$r.Height/2)
  [void][M]::SetCursorPos($x-3,$y-2); Start-Sleep -Milliseconds 300
  [void][M]::SetCursorPos($x,$y); Start-Sleep -Milliseconds 500
  Press $true
  'menu item clicked: ' + $found.Current.Name + ' at ' + $x + ',' + $y
  exit 0
}

if($Mode -eq 'iconclick'){
  # find the amber Munazzil icon in the open native menu (menu is not exposed to UI Automation) and click its row
  Add-Type -AssemblyName System.Drawing, System.Windows.Forms
  $clickX=[int]$A; $clickY=[int]$B
  $sc=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds
  $im=New-Object System.Drawing.Bitmap($sc.Width,$sc.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size)
  $im.Save($C+'.png')
  $n=0;$sx=0;$sy=0
  for($px=[Math]::Max(0,$clickX+12);$px -lt [Math]::Min($sc.Width,$clickX+48);$px++){ for($py=$clickY;$py -lt [Math]::Min($sc.Height,$clickY+400);$py++){ $pix=$im.GetPixel($px,$py); if([Math]::Abs($pix.R-217) -le 14 -and [Math]::Abs($pix.G-145) -le 14 -and [Math]::Abs($pix.B-22) -le 14){ $n++;$sx+=$px;$sy+=$py } } }
  $g.Dispose(); $im.Dispose()
  "icon pixels found: $n" | Out-File ($C+".txt")
  if($n -lt 80){ 'menu icon not found'; exit 2 }
  $cx=[int]($sx/$n); $cy=[int]($sy/$n)
  $tx=$cx+110
  [void][M]::SetCursorPos($tx-3,$cy-2); Start-Sleep -Milliseconds 300
  [void][M]::SetCursorPos($tx,$cy); Start-Sleep -Milliseconds 500
  Press $true
  'menu row clicked at ' + $tx + ',' + $cy + ' (icon pixels ' + $n + ')'
  exit 0
}
