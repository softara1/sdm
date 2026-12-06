# capture helper (capture agent). Recording with ffmpeg gdigrab, visible cursor, eased cursor travel.
Add-Type -AssemblyName System.Windows.Forms,System.Drawing,UIAutomationClient,UIAutomationTypes
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class CapU { [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y); [DllImport("user32.dll")] public static extern bool GetCursorPos(out POINT p); [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint dx,uint dy,uint d,UIntPtr e); [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr h,int x,int y,int w,int ht,bool r); [StructLayout(LayoutKind.Sequential)] public struct POINT { public int X; public int Y; } }'
$script:rec = $null
function Cap-Screen { $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; "$($b.Width)x$($b.Height)" }
function Rec-Start($file,[int]$fps=30){
  $script:recFile=$file
  $args2 = @('-y','-f','gdigrab','-framerate',"$fps",'-draw_mouse','1','-i','desktop','-c:v','libx264','-preset','ultrafast','-crf','20','-pix_fmt','yuv420p',$file)
  $script:rec = Start-Process ffmpeg -ArgumentList $args2 -PassThru -WindowStyle Hidden -RedirectStandardError "$file.log"
  Start-Sleep -Seconds 2
}
function Rec-Stop {
  if($script:rec -and -not $script:rec.HasExited){
    # graceful stop: send 'q' is not possible without stdin; use Ctrl+C equivalent via taskkill without /F
    Start-Sleep -Seconds 1
    Stop-Process -Id $script:rec.Id -ErrorAction SilentlyContinue
    $script:rec.WaitForExit(15000) | Out-Null
  }
}
function Cur-Move($x,$y,[int]$ms=700){
  $p=New-Object CapU+POINT; [CapU]::GetCursorPos([ref]$p) | Out-Null
  $n=[Math]::Max(8,[int]($ms/16)); $x0=$p.X; $y0=$p.Y
  for($i=1;$i -le $n;$i++){ $t=$i/$n; $e=$t*$t*(3-2*$t); [CapU]::SetCursorPos([int]($x0+($x-$x0)*$e),[int]($y0+($y-$y0)*$e)) | Out-Null; Start-Sleep -Milliseconds 16 }
}
function Cur-Click($x,$y){ Cur-Move $x $y; Start-Sleep -Milliseconds 250; [CapU]::mouse_event(2,0,0,0,[UIntPtr]::Zero); Start-Sleep -Milliseconds 80; [CapU]::mouse_event(4,0,0,0,[UIntPtr]::Zero); Start-Sleep -Milliseconds 400 }
function Snap($path){ $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save($path); $g.Dispose(); $im.Dispose() }
