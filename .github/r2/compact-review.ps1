param([Parameter(Mandatory)][string]$Capture)
$ErrorActionPreference = 'Stop'
$Capture = (Resolve-Path -LiteralPath $Capture).Path
$app = "$env:LOCALAPPDATA\Programs\SDM"
$root = Join-Path $env:RUNNER_TEMP 'sdm-compact-review'
$report = Join-Path $Capture 'compact-proof.txt'
$https = Join-Path $Capture 'https-proof.txt'
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class CompactDisplay {
  [StructLayout(LayoutKind.Sequential)] public struct R { public int L,T,Rt,B; }
  [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr h, out R r);
  [DllImport("user32.dll")] public static extern uint GetDpiForWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
  [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr h, IntPtr after, int x, int y, int cx, int cy, uint flags);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out R r);
  [DllImport("user32.dll", CharSet=CharSet.Unicode, ExactSpelling=true)] static extern bool EnumDisplaySettingsW(string d, int m, IntPtr devmode);
  [DllImport("user32.dll", CharSet=CharSet.Unicode, ExactSpelling=true)] static extern int ChangeDisplaySettingsW(IntPtr devmode, int flags);
  public static int Set1920() {
    IntPtr mem = Marshal.AllocHGlobal(220);
    try {
      for (int i=0;i<220;i+=4) Marshal.WriteInt32(mem,i,0);
      Marshal.WriteInt16(mem,68,220);
      if(!EnumDisplaySettingsW(null,-1,mem)) return -100;
      Marshal.WriteInt32(mem,72,0x00180000);
      Marshal.WriteInt32(mem,172,1920); Marshal.WriteInt32(mem,176,1080);
      return ChangeDisplaySettingsW(mem,0);
    } finally { Marshal.FreeHGlobal(mem); }
  }
}
'@
[CompactDisplay]::SetProcessDPIAware() | Out-Null
$screen = [Windows.Forms.Screen]::PrimaryScreen.Bounds
if ($screen.Width -lt 1580 -or $screen.Height -lt 1040) {
  $mode = [CompactDisplay]::Set1920()
  "Change to 1920x1080 result=$mode" | Add-Content $report
  Start-Sleep -Seconds 2
}
function Stop-Sdm { Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep -Milliseconds 1300 }
function Until([scriptblock]$Check, [int]$Seconds, [string]$Label) {
  $until = (Get-Date).AddSeconds($Seconds)
  do { try { $v = & $Check; if ($v) { return $v } } catch {}; Start-Sleep -Milliseconds 450 } while ((Get-Date) -lt $until)
  throw "Timed out: $Label"
}
function Get-Status {
  $json = (& "$app\sdm-cli.exe" status 2>&1 | Out-String)
  if ($LASTEXITCODE -eq 0) { ConvertFrom-Json $json }
}
function Launch([string]$Lang,[int]$Zoom,[int]$Width,[int]$Height,[string]$Label) {
  Stop-Sdm
  $env:SDM_DATA_DIR = Join-Path $root $Label
  $env:SDM_FIT_AUDIT = Join-Path $env:SDM_DATA_DIR 'fit.txt'
  New-Item -ItemType Directory -Force $env:SDM_DATA_DIR | Out-Null
  $seed = @{ version=2; next_id=1; items=@(); settings=@{ language=$Lang; language_asked=$true; helpers_asked=$true; extension_asked=$true; update_check=$false; drop_target=$false; torrent_dht=$false; torrent_lsd=$false; torrent_upnp=$false; torrent_incoming=$false; show_complete=$true; max_connections=1; automation_api=$true; remote_on=$false; interface_size=$Zoom; window=@(8,8,$Width,$Height) } }
  $seed | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath (Join-Path $env:SDM_DATA_DIR 'downloads.json')
  $p = Start-Process "$app\sdm.exe" -PassThru
  $h = Until { $p.Refresh(); if ($p.MainWindowHandle -ne 0) { $p.MainWindowHandle } } 22 "$Label window"
  Until { $null -ne (Get-Status) } 12 "$Label status" | Out-Null
  return $h
}
function Shot([string]$Name,[IntPtr]$Handle) {
  [CompactDisplay+R]$r = [CompactDisplay+R]::new()
  if (-not [CompactDisplay]::GetWindowRect($Handle,[ref]$r)) { throw 'GetWindowRect failed' }
  $rgn = [Drawing.Rectangle]::new($r.L,$r.T,$r.Rt-$r.L,$r.B-$r.T)
  $rgn.Intersect([Windows.Forms.Screen]::FromHandle($Handle).Bounds)
  if ($rgn.Width -le 0 -or $rgn.Height -le 0) { throw 'Window is not visible on the desktop' }
  $im=[Drawing.Bitmap]::new($rgn.Width,$rgn.Height); $g=[Drawing.Graphics]::FromImage($im)
  try { $g.CopyFromScreen($rgn.Location,[Drawing.Point]::Empty,$rgn.Size); $im.Save((Join-Path $Capture "$Name.png"),[Drawing.Imaging.ImageFormat]::Png) }
  finally { $g.Dispose(); $im.Dispose() }
  return $rgn
}
try {
  foreach ($lang in 'en','ar') {
    foreach ($size in @(@{Label='narrow';W=1024;H=650},@{Label='roomy';W=1536;H=975})) {
      $name = "compact-$lang-$($size.Label)"
      try {
        $h = Launch $lang 150 $size.W $size.H $name
        [CompactDisplay]::SetWindowPos($h,[IntPtr]::Zero,4,4,0,0,0x41) | Out-Null
        Start-Sleep -Milliseconds 900
        [CompactDisplay+R]$c = [CompactDisplay+R]::new()
        if (-not [CompactDisplay]::GetClientRect($h,[ref]$c)) { throw 'GetClientRect failed' }
        $dpi = [CompactDisplay]::GetDpiForWindow($h)
        $s = Shot $name $h
        "$name appZoom=150% OSWindowDpi=$dpi client=$($c.Rt)x$($c.B) captured=$($s.Width)x$($s.Height)" | Add-Content $report
        if (Test-Path $env:SDM_FIT_AUDIT) { Get-Content $env:SDM_FIT_AUDIT | ForEach-Object { "$name fit: $_" } | Add-Content $report }
      } catch { "$name UNVERIFIED: $($_.Exception.Message)" | Add-Content $report }
    }
  }
  try {
    $h = Launch 'en' 100 990 650 'https-en'
    $out = Join-Path $root 'received'
    New-Item -ItemType Directory -Force $out | Out-Null
    $url = 'https://raw.githubusercontent.com/github/gitignore/main/LICENSE'
    $expected = '36ffd9dc085d529a7e60e1276d73ae5a030b020313e6c5408593a6ae2af39673'
    Start-Process "$app\sdm.exe" -ArgumentList @('/d',$url,'/p',('"'+$out+'"'),'/n')
    $item = Until { (Get-Status).downloads | Where-Object { $_.file -eq 'LICENSE' -and $_.status -eq 'Complete' } | Select-Object -First 1 } 32 'SDM HTTPS completion'
    Shot 'https-en-complete' $h | Out-Null
    $hash = (Get-FileHash -LiteralPath $item.path -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($hash -cne $expected -or $item.size -ne 6555) { throw "Unexpected HTTPS bytes size=$($item.size) sha256=$hash" }
    "PASS: installed SDM completed $url; 6555 bytes; SHA-256 $hash" | Set-Content $https
  } catch { "FAIL: $($_.Exception.Message)" | Set-Content $https }
} finally {
  Stop-Sdm
  Remove-Item Env:SDM_DATA_DIR,Env:SDM_FIT_AUDIT -ErrorAction SilentlyContinue
}
