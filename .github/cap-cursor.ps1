# Visible pointer overlay: the runner session has no drawn mouse cursor, so draw one (arrow + click ring) in a topmost layered form that follows the real cursor position.
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class K { [DllImport("user32.dll")] public static extern short GetAsyncKeyState(int v); [DllImport("user32.dll")] public static extern int GetWindowLong(IntPtr h,int i); [DllImport("user32.dll")] public static extern int SetWindowLong(IntPtr h,int i,int v); }'
$f = New-Object System.Windows.Forms.Form
$f.FormBorderStyle='None'; $f.ShowInTaskbar=$false; $f.TopMost=$true; $f.StartPosition='Manual'
$f.Size = New-Object System.Drawing.Size(72,72); $f.BackColor=[System.Drawing.Color]::Magenta; $f.TransparencyKey=[System.Drawing.Color]::Magenta
$script:down=$false
$f.Add_Shown({ $ex=[K]::GetWindowLong($f.Handle,-20); [K]::SetWindowLong($f.Handle,-20,($ex -bor 0x80020 -bor 0x80 -bor 0x08000000)) | Out-Null })
$f.Add_Paint({ param($s,$e) $g=$e.Graphics; $g.SmoothingMode='AntiAlias'
  if($script:down){ $pen=New-Object System.Drawing.Pen([System.Drawing.Color]::FromArgb(255,255,140,0),6); $g.DrawEllipse($pen,2,2,44,44) }
  $pts=@((New-Object System.Drawing.Point(6,6)),(New-Object System.Drawing.Point(6,30)),(New-Object System.Drawing.Point(12,25)),(New-Object System.Drawing.Point(17,36)),(New-Object System.Drawing.Point(21,34)),(New-Object System.Drawing.Point(16,23)),(New-Object System.Drawing.Point(24,23)))
  $g.FillPolygon([System.Drawing.Brushes]::White,$pts); $g.DrawPolygon((New-Object System.Drawing.Pen([System.Drawing.Color]::Black,2)),$pts) })
$t = New-Object System.Windows.Forms.Timer; $t.Interval=8
$t.Add_Tick({ $p=[System.Windows.Forms.Cursor]::Position; $d=(([K]::GetAsyncKeyState(1) -band 0x8000) -ne 0); $f.Location=New-Object System.Drawing.Point(($p.X-6),($p.Y-6)); if($d -ne $script:down){ $script:down=$d; $f.Invalidate() } })
$t.Start()
[System.Windows.Forms.Application]::Run($f)
