# capture helper (capture agent). Recording with ffmpeg gdigrab, visible cursor, eased cursor travel.
$env:SDM_ZOOM="2"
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
Add-Type -TypeDefinition @'
using System; using System.Runtime.InteropServices; using System.Collections.Generic;
public class R2 {
 [StructLayout(LayoutKind.Sequential, CharSet=CharSet.Unicode)] public struct DM {
  [MarshalAs(UnmanagedType.ByValTStr, SizeConst=32)] public string dmDeviceName;
  public ushort dmSpecVersion, dmDriverVersion, dmSize, dmDriverExtra; public uint dmFields; public int dmPositionX, dmPositionY; public uint dmDisplayOrientation, dmDisplayFixedOutput;
  public short dmColor, dmDuplex, dmYResolution, dmTTOption, dmCollate;
  [MarshalAs(UnmanagedType.ByValTStr, SizeConst=32)] public string dmFormName;
  public ushort dmLogPixels; public uint dmBitsPerPel, dmPelsWidth, dmPelsHeight, dmDisplayFlags, dmDisplayFrequency, dmICMMethod, dmICMIntent, dmMediaType, dmDitherType, dmReserved1, dmReserved2, dmPanningWidth, dmPanningHeight; }
 [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern bool EnumDisplaySettings(string d,int m,ref DM dm);
 [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int ChangeDisplaySettingsEx(string d, ref DM dm, IntPtr h, int f, IntPtr l);
 public static string Modes(){ var dm=new DM(); dm.dmSize=(ushort)Marshal.SizeOf(typeof(DM)); var s=new SortedSet<string>(); int i=0; while(EnumDisplaySettings(null,i++,ref dm)) s.Add(dm.dmPelsWidth+"x"+dm.dmPelsHeight); return string.Join(",",s); }
 public static int Set(int w,int h){ var dm=new DM(); dm.dmSize=(ushort)Marshal.SizeOf(typeof(DM)); EnumDisplaySettings(null,-1,ref dm); dm.dmPelsWidth=(uint)w; dm.dmPelsHeight=(uint)h; dm.dmFields=0x80000|0x100000; return ChangeDisplaySettingsEx(null, ref dm, IntPtr.Zero, 1, IntPtr.Zero); }
}
'@
function Cur-Move($x,$y,[int]$ms=700){
  $p=New-Object CapU+POINT; [CapU]::GetCursorPos([ref]$p) | Out-Null
  $n=[Math]::Max(8,[int]($ms/16)); $x0=$p.X; $y0=$p.Y
  for($i=1;$i -le $n;$i++){ $t=$i/$n; $e=$t*$t*(3-2*$t); [CapU]::SetCursorPos([int]($x0+($x-$x0)*$e),[int]($y0+($y-$y0)*$e)) | Out-Null; Start-Sleep -Milliseconds 16 }
}

$script:ArMap=@{}
if($env:CAP_LANG -eq 'ar'){ foreach($ln in [IO.File]::ReadAllLines((Join-Path $PSScriptRoot '..\sdm\i18n\ar.tsv'),[Text.Encoding]::UTF8)){ if($ln.StartsWith('#') -or $ln.StartsWith('@')){continue}; $f=$ln.Split("`t"); if($f.Count -ge 3 -and $f[1] -and $f[2]){ $script:ArMap[$f[1]]=$f[2]; $k2=($f[1] -replace '&',''); if($k2 -ne $f[1] -and -not $script:ArMap.ContainsKey($k2)){ $script:ArMap[$k2]=($f[2] -replace '&','') } } } }
function Tr($n){ if($env:CAP_LANG -eq 'ar' -and $n -and $script:ArMap.ContainsKey($n)){ return $script:ArMap[$n] }; return $n }
function Cur-Click($x,$y){ if($env:CAP_LANG -eq 'ar' -and $y -le 160){ $x = 1920 - $x }; Cur-Move $x $y; Start-Sleep -Milliseconds 250; [CapU]::mouse_event(2,0,0,0,[UIntPtr]::Zero); Start-Sleep -Milliseconds 80; [CapU]::mouse_event(4,0,0,0,[UIntPtr]::Zero); Start-Sleep -Milliseconds 400 }
function Snap($path){ $b=[System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $im=New-Object System.Drawing.Bitmap($b.Width,$b.Height); $g=[System.Drawing.Graphics]::FromImage($im); $g.CopyFromScreen(0,0,0,0,$im.Size); $im.Save($path); $g.Dispose(); $im.Dispose() }

function UIAClickName($name){ $root=[System.Windows.Automation.AutomationElement]::RootElement; $e=$root.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$name))); if($e){ $r=$e.Current.BoundingRectangle; Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); return $true }; return $false }
function Dump-Ui([string]$tag){ try { $root=[System.Windows.Automation.AutomationElement]::RootElement; "== UI dump $tag ==" ; foreach($w in $root.FindAll('Children',[System.Windows.Automation.Condition]::TrueCondition)){ if($w.Current.Name -and $w.Current.ProcessId -ne $PID){ $r=$w.Current.BoundingRectangle; "top '$($w.Current.Name)' [$([int]$r.X),$([int]$r.Y) $([int]$r.Width)x$([int]$r.Height)] pid $($w.Current.ProcessId)" } } } catch { "dump err $_" } }
function Dump-App($procId,[string]$tag){ try { $root=[System.Windows.Automation.AutomationElement]::RootElement; "== app dump $tag =="; $c=New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ProcessIdProperty,$procId); foreach($w in $root.FindAll('Children',$c)){ "WIN '$($w.Current.Name)'"; $n=0; foreach($e in $w.FindAll('Descendants',[System.Windows.Automation.Condition]::TrueCondition)){ if($e.Current.Name -and $n++ -lt 70){ $r=$e.Current.BoundingRectangle; "  $($e.Current.ControlType.ProgrammaticName.Replace('ControlType.','')) '$($e.Current.Name)' [$([int]$r.X),$([int]$r.Y) $([int]$r.Width)x$([int]$r.Height)]" } } } } catch { "dump err $_" } }
function Hide-Term { Get-Process WindowsTerminal,OpenConsole -ErrorAction SilentlyContinue | ForEach-Object { if ($_.MainWindowHandle -ne 0) { [CapU]::ShowWindow($_.MainWindowHandle,6) | Out-Null } } }
function Make-Media($dir){
  New-Item -ItemType Directory -Force $dir | Out-Null
  ffmpeg -v error -y -f lavfi -i "sine=frequency=440:duration=240" -b:a 192k "$dir\relaxing-tone.mp3"
  ffmpeg -v error -y -f lavfi -i "testsrc2=size=1280x720:rate=30:duration=90" -f lavfi -i "sine=frequency=330:duration=90" -c:v libx264 -b:v 6M -c:a aac -shortest "$dir\sample-video.mp4"
  python "$PSScriptRoot\cap-media.py" $dir
  Add-Type -AssemblyName System.Drawing
  $bm=New-Object System.Drawing.Bitmap(1920,1080); $g=[System.Drawing.Graphics]::FromImage($bm); $br=New-Object System.Drawing.Drawing2D.LinearGradientBrush((New-Object System.Drawing.Point(0,0)),(New-Object System.Drawing.Point(1920,1080)),[System.Drawing.Color]::FromArgb(255,20,90,160),[System.Drawing.Color]::FromArgb(255,240,160,40)); $g.FillRectangle($br,0,0,1920,1080)
  $f=New-Object System.Drawing.Font('Segoe UI',72); $g.DrawString('Sample photo',$f,[System.Drawing.Brushes]::White,100,420); $g.Dispose(); $bm.Save("$dir\photo-sample.jpg",[System.Drawing.Imaging.ImageFormat]::Jpeg); $bm.Dispose()
  $sz="C:\Program Files\7-Zip\7z.exe"; & $sz a -t7z "$dir\data-backup.7z" "$dir\report-sample.pdf" "$dir\slides-sample.docx" "$dir\sheet-sample.xlsx" "$dir\photo-sample.jpg" | Out-Null
  Copy-Item "$env:WINDIR\System32\notepad.exe" "$dir\installer-sample.exe" -Force
  try { $fs=New-Object -ComObject IMAPI2FS.MsftFileSystemImage; $fs.FileSystemsToCreate=3; $fs.VolumeName='SAMPLE'; $fs.Root.AddTree("$dir\isosrc",$false) } catch {}
  New-Item -ItemType Directory -Force "$dir\isosrc" | Out-Null; Copy-Item "$dir\report-sample.pdf","$dir\photo-sample.jpg","$dir\relaxing-tone.mp3" "$dir\isosrc" -Force
  try { $fs=New-Object -ComObject IMAPI2FS.MsftFileSystemImage; $fs.FileSystemsToCreate=3; $fs.VolumeName='SAMPLE'; $fs.Root.AddTree("$dir\isosrc",$false); $res=$fs.CreateResultImage(); $st=$res.ImageStream
    Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices.ComTypes; public class IsoW { public static void Save(object o,string p){ IStream s=(IStream)o; System.Runtime.InteropServices.ComTypes.STATSTG st; s.Stat(out st,1); var fo=System.IO.File.OpenWrite(p); byte[] b=new byte[65536]; IntPtr pr=System.Runtime.InteropServices.Marshal.AllocHGlobal(4); long left=st.cbSize; while(left>0){ s.Read(b,b.Length,pr); int n=System.Runtime.InteropServices.Marshal.ReadInt32(pr); if(n<=0)break; fo.Write(b,0,n); left-=n;} fo.Close(); } }'
    [IsoW]::Save($st,"$dir\linux-sample.iso") } catch { "iso failed: $_" }
  if(-not (Test-Path "$dir\linux-sample.iso")){ $b=New-Object byte[] (30MB); (New-Object System.Random 3).NextBytes($b); [IO.File]::WriteAllBytes("$dir\linux-sample.iso",$b) }
  Get-ChildItem $dir -File | % { "media: $($_.Name) $($_.Length)" }
}

function Prep-Desktop([int]$w=1920,[int]$h=1080){
  "set $w x $h -> $([R2]::Set($w,$h))"; Start-Sleep 2
  # no version/test-mode watermark text, solid dark-blue background, auto-hide taskbar, no desktop icons
  Set-ItemProperty 'HKCU:\Control Panel\Desktop' -Name PaintDesktopVersion -Value 0 -ErrorAction SilentlyContinue
  Set-ItemProperty 'HKCU:\Control Panel\Desktop' -Name WallPaper -Value '' -ErrorAction SilentlyContinue
  Set-ItemProperty 'HKCU:\Control Panel\Colors' -Name Background -Value '24 52 88' -ErrorAction SilentlyContinue
  Set-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced' -Name HideIcons -Value 1 -ErrorAction SilentlyContinue
  $k='HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\StuckRects3'; try { $v=(Get-ItemProperty $k).Settings; $v[8]=3; Set-ItemProperty $k -Name Settings -Value $v } catch { "taskbar autohide failed: $_" }
  Stop-Process -Name explorer -Force -ErrorAction SilentlyContinue; Start-Sleep 4
  if(-not (Get-Process explorer -ErrorAction SilentlyContinue)){ Start-Process explorer.exe; Start-Sleep 4 }
  [CapU]::SetCursorPos(900,500) | Out-Null
}
function Cur-RClick($x,$y){ Cur-Move $x $y; Start-Sleep -Milliseconds 250; [CapU]::mouse_event(8,0,0,0,[UIntPtr]::Zero); Start-Sleep -Milliseconds 80; [CapU]::mouse_event(16,0,0,0,[UIntPtr]::Zero); Start-Sleep -Milliseconds 600 }
function Install-Final($setup){
  Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
  $root=[System.Windows.Automation.AutomationElement]::RootElement
  $pn=[System.Windows.Automation.AutomationElement]::NameProperty
  $app = Join-Path $env:LOCALAPPDATA 'Programs\SDM\sdm.exe'
  Start-Process $setup; Start-Sleep 5
  for($i=0;$i -lt 40;$i++){
    foreach($pair in @(@('Select Setup Install Mode','Install for me only (recommended)'),@('Select Setup Language','OK'),@('Setup - Sudan Download Manager 1.0.0','Next'),@('Setup - Sudan Download Manager 1.0.0','Install'),@('Setup - Sudan Download Manager 1.0.0','Finish'))){
      foreach($w in $root.FindAll('Children',(New-Object System.Windows.Automation.PropertyCondition($pn,$pair[0])))){
        $b=$w.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition($pn,$pair[1])))
        if($b){ try { $b.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke(); "install click $($pair[1])"; Start-Sleep 2 } catch {} }
      }
    }
    if((Test-Path $app) -and -not (Get-Process | ? { $_.MainWindowTitle -like 'Setup - Sudan*' })){ Start-Sleep 3; break }
    Start-Sleep 2
  }
  Get-Process sdm,SDM-setup -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
  Start-Sleep 2
  "installed: $(Test-Path $app)"
}
function Pick-Lang {
  $root=[System.Windows.Automation.AutomationElement]::RootElement
  $pn=[System.Windows.Automation.AutomationElement]::NameProperty
  $ct=[System.Windows.Automation.AutomationElement]::ControlTypeProperty
  for($t=0;$t -lt 8;$t++){
    $li=$null
    $cond=New-Object System.Windows.Automation.PropertyCondition($ct,[System.Windows.Automation.ControlType]::ListItem)
    foreach($e in $root.FindAll('Descendants',$cond)){ $nm=($e.Current.Name -replace '[\u2066-\u2069]',''); if((($env:CAP_LANG -ne 'ar') -and ($nm -eq 'English')) -or (($env:CAP_LANG -eq 'ar') -and ($nm -like ('*'+"$([char]0x0627)$([char]0x0644)$([char]0x0639)$([char]0x0631)$([char]0x0628)$([char]0x064A)$([char]0x0629)"+'*') -or $nm -like '*Arabic*'))){ $r=$e.Current.BoundingRectangle; if($r.Width -gt 0 -and $r.Y -gt 0){ $li=$e; break } } }
    if(-not $li){ Start-Sleep 1; continue }
    $r=$li.Current.BoundingRectangle; "lang pick: $nm at $([int]$r.X),$([int]$r.Y)"
    Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); Start-Sleep 1.5
    $p=$li; $win=$null
    for($i=0;$i -lt 8;$i++){ $p=[System.Windows.Automation.TreeWalker]::ControlViewWalker.GetParent($p); if(-not $p){break}; if($p.Current.ControlType -eq [System.Windows.Automation.ControlType]::Window){ $win=$p; break } }
    $scope=$root; if($win){ $scope=$win }
    foreach($bn in 'OK','Select','Continue','Apply','Done'){ $b=$scope.FindFirst('Descendants',(New-Object System.Windows.Automation.PropertyCondition($pn,$bn))); if($b){ $r=$b.Current.BoundingRectangle; if($r.Width -gt 0){ Cur-Click ([int]($r.X+$r.Width/2)) ([int]($r.Y+$r.Height/2)); "lang btn $bn"; Start-Sleep 2; break } } }
    break
  }
}
# h 1796578264
# c 1796578270
# i 1796578276
# k 1796578281
# l 1796578287
# m 1796578292
# n 1796578298
# o 1796578304
# j 1796578309
# z2 h 1796587206
# z2 n 1796587212
# z2 c 1796587217
# z2 f 1796588043
# z2 i 1796588049
# z2 j 1796588055
# z2 k 1796588060
# z2 l 1796588066
# z2 m 1796588071
# z2 o 1796588077
# z2 l fix 1796589077
# z2 k dbg 1796590919
# z2 c pre 1796591829
# z2 c pre2 1796591836
# z2 c pre3 1796593777
# z2 c pre4 1796594168
# z2 c pre5 1796594714
# z2 c pre6 1796595326
# z2 c docx 1796596906
# z2 o2 1796597518
# z2 c docx2 1796597538
# z2 o3 1796598293
# ar test 1796598969
# ar2 1796600111
# ar run c 1796600917
# ar run f 1796600922
# ar run i 1796600926
# ar run k 1796600930
# ar run l 1796600934
# ar run m 1796600938
# ar run n 1796600943
# ar run o 1796600947
# ar run2 n 1796601916
# ar run2 o 1796601920
# ar k2 1796601955
# ar c2 1796601991
# ar run3 n 1796602854
# ar run3 o 1796602858
# v1 1796602976
# v2 1796602984
# v3 1796603719
# v4 1796604733
# v5 1796605668
# v6 1796606305
# v7 1796606943
# v8 1796607579
# v9 1796608219
# v10 1796609066
# v11 1796609705
# v12 1796610343
# v12ar 1796610349
# v13 1796611233
# v14ar 1796612067
# v15 1796613705
# v16 1796613714
# v16ar 1796613735
# v17 1796615200
# v18 1796615226
# v18ar 1796615242
# v19 1796616154
# v20 1796617011
# v21 1796618060
# v22 1796618219
# v23 1796618878
# v24 1796619810
# v25 1796620629
# v26 1796621443
# v27 1796622257
# v28 1796622998
# v29 1796623743
# v30 1796624754
# v31 1796625591
# v32 1796626416
# v33 1796627066
# v34 1796627930
# v35 1796628914
# v36 1796629186
# v37 1796629812
# v37b 1796629828
