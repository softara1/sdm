Add-Type -AssemblyName System.Windows.Forms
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
"modes (native): $([R2]::Modes())"
"screen: $([System.Windows.Forms.Screen]::PrimaryScreen.Bounds)"
Get-CimInstance Win32_VideoController | % { "gpu: $($_.Name) drv $($_.DriverVersion) $($_.CurrentHorizontalResolution)x$($_.CurrentVerticalResolution)" }
"set 1920x1080 -> $([R2]::Set(1920,1080)) (0=ok,-2=bad mode)"
Start-Sleep 2
"screen after: $([System.Windows.Forms.Screen]::PrimaryScreen.Bounds)"
