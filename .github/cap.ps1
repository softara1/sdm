# capture helper (capture agent). Recording with ffmpeg gdigrab, visible cursor, eased cursor travel.
Add-Type -AssemblyName System.Windows.Forms,System.Drawing,UIAutomationClient,UIAutomationTypes
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class CapU { [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y); [DllImport("user32.dll")] public static extern bool GetCursorPos(out POINT p); [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint dx,uint dy,uint d,UIntPtr e); [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h,int c); [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr h,int x,int y,int w,int ht,bool r); [StructLayout(LayoutKind.Sequential)] public struct POINT { public int X; public int Y; } }'
$script:rec = $null
function Cap-Screen { $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; "$($b.Width)x$($b.Height)" }
function Rec-Start($file,[int]$fps=30){
  $script:recFile=$file
  $psi=New-Object System.Diagnostics.ProcessStartInfo
  $psi.FileName=(Get-Command ffmpeg).Source
  $psi.Arguments="-y -f gdigrab -framerate $fps -draw_mouse 1 -i desktop -c:v libx264 -preset ultrafast -crf 20 -pix_fmt yuv420p `"$file`""
  $psi.RedirectStandardInput=$true; $psi.RedirectStandardError=$true; $psi.UseShellExecute=$false; $psi.CreateNoWindow=$true
  $script:rec=[System.Diagnostics.Process]::Start($psi)
  $script:recErr=$script:rec.StandardError.ReadToEndAsync()
  Start-Sleep -Seconds 2
}
function Rec-Stop {
  if($script:rec -and -not $script:rec.HasExited){ Start-Sleep -Seconds 1; $script:rec.StandardInput.WriteLine('q'); $script:rec.StandardInput.Flush(); $script:rec.WaitForExit(30000) | Out-Null }
  if($script:recErr){ try { ($script:recErr.Result -split "`n" | Select-Object -Last 6) -join "`n" | Set-Content "$($script:recFile).log" } catch {} }
}
Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class Res { [StructLayout(LayoutKind.Sequential, CharSet=CharSet.Ansi)] public struct DM { [MarshalAs(UnmanagedType.ByValTStr, SizeConst=32)] public string n; public short a,b,c,d; public int f; public short o,col,dup,yr,tt,sc; [MarshalAs(UnmanagedType.ByValTStr, SizeConst=32)] public string fn; public short lg; public int bpp,w,h,fl,freq,i1,i2,i3,i4,i5; } [DllImport("user32.dll")] public static extern bool EnumDisplaySettings(string d,int m,ref DM dm); [DllImport("user32.dll")] public static extern int ChangeDisplaySettings(ref DM dm,int f); public static string Modes(){ var dm=new DM(); dm.c=(short)Marshal.SizeOf(typeof(DM)); var r=new System.Collections.Generic.HashSet<string>(); int i=0; while(EnumDisplaySettings(null,i++,ref dm)) r.Add(dm.w+"x"+dm.h); return string.Join(",",r);} public static int Set(int w,int h){ var dm=new DM(); dm.c=(short)Marshal.SizeOf(typeof(DM)); EnumDisplaySettings(null,-1,ref dm); dm.w=w; dm.h=h; dm.f=0x80000|0x100000; return ChangeDisplaySettings(ref dm,0);} }'
function Cur-Move($x,$y,[int]$ms=700){
  $p=New-Object CapU+POINT; [CapU]::GetCursorPos([ref]$p) | Out-Null
  $n=[Math]::Max(8,[int]($ms/16)); $x0=$p.X; $y0=$p.Y
  for($i=1;$i -le $n;$i++){ $t=$i/$n; $e=$t*$t*(3-2*$t); [CapU]::SetCursorPos([int]($x0+($x-$x0)*$e),[int]($y0+($y-$y0)*$e)) | Out-Null; Start-Sleep -Milliseconds 16 }
}
function Cur-Click($x,$y){ Cur-Move $x $y; Start-Sleep -Milliseconds 250; [CapU]::mouse_event(2,0,0,0,[UIntPtr]::Zero); Start-Sleep -Milliseconds 80; [CapU]::mouse_event(4,0,0,0,[UIntPtr]::Zero); Start-Sleep -Milliseconds 400 }
function Snap($path){ $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save($path); $g.Dispose(); $im.Dispose() }

function UIAClickName($name){ $root=[System.Windows.Automation.AutomationElement]::RootElement; $e=$root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$name))); if($e){ $r=$e.Current.BoundingRectangle; Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); return $true }; return $false }
function Dump-Ui([string]$tag){ try { $root=[System.Windows.Automation.AutomationElement]::RootElement; "== UI dump $tag ==" ; foreach($w in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ if($w.Current.Name -and $w.Current.ProcessId -ne $PID){ $r=$w.Current.BoundingRectangle; "top '$($w.Current.Name)' [$([int]$r.X),$([int]$r.Y) $([int]$r.Width)x$([int]$r.Height)] pid $($w.Current.ProcessId)" } } } catch { "dump err $_" } }
function Dump-App($procId,[string]$tag){ try { $root=[System.Windows.Automation.AutomationElement]::RootElement; "== app dump $tag =="; $c=New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ProcessIdProperty,$procId); foreach($w in $root.FindAll('Children',$c)){ "WIN '$($w.Current.Name)'"; $n=0; foreach($e in $w.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.Name -and $n++ -lt 70){ $r=$e.Current.BoundingRectangle; "  $($e.Current.ControlType.ProgrammaticName.Replace('ControlType.','')) '$($e.Current.Name)' [$([int]$r.X),$([int]$r.Y) $([int]$r.Width)x$([int]$r.Height)]" } } } } catch { "dump err $_" } }
function Hide-Term { Get-Process WindowsTerminal,OpenConsole -ErrorAction SilentlyContinue | ForEach-Object { if ($_.MainWindowHandle -ne 0) { [CapU]::ShowWindow($_.MainWindowHandle,6) | Out-Null } } }
function Make-Media($dir){
  New-Item -ItemType Directory -Force $dir | Out-Null
  ffmpeg -v error -y -f lavfi -i "sine=frequency=440:duration=240" -b:a 192k "$dir\relaxing-tone.mp3"
  ffmpeg -v error -y -f lavfi -i "testsrc2=size=1280x720:rate=30:duration=90" -f lavfi -i "sine=frequency=330:duration=90" -c:v libx264 -b:v 6M -c:a aac -shortest "$dir\sample-video.mp4"
  $rng = New-Object System.Random 5; $b = New-Object byte[] 1MB
  foreach($x in @(@('archive-sample.zip',20),@('data-backup.7z',18),@('linux-sample.iso',40),@('installer-sample.exe',25),@('report-sample.pdf',12),@('slides-sample.docx',8),@('sheet-sample.xlsx',8),@('photo-sample.jpg',9),@('big-file.bin',60))){ $fs=[IO.File]::OpenWrite("$dir\$($x[0])"); 1..$x[1] | % { $rng.NextBytes($b); $fs.Write($b,0,$b.Length) }; $fs.Close() }
}
