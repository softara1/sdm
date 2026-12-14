param([Parameter(Mandatory)][string]$Capture)
$ErrorActionPreference = 'Stop'
$Capture = (Resolve-Path -LiteralPath $Capture).Path
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
Add-Type -TypeDefinition @'
using System; using System.Runtime.InteropServices;
public static class QaUi {
 [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h,int mode);
}
'@
function Hide-Terminals {
  Get-Process WindowsTerminal,OpenConsole -ErrorAction SilentlyContinue | Where-Object MainWindowHandle -ne 0 | ForEach-Object { [QaUi]::ShowWindow($_.MainWindowHandle,6) | Out-Null }
}
function Shot([string]$Name) {
  Start-Sleep -Milliseconds 450
  $b = [Windows.Forms.Screen]::PrimaryScreen.Bounds
  $im = [Drawing.Bitmap]::new($b.Width,$b.Height)
  $g = [Drawing.Graphics]::FromImage($im)
  try { $g.CopyFromScreen($b.Location,[Drawing.Point]::Empty,$im.Size); $im.Save((Join-Path $Capture "$Name.png"),[Drawing.Imaging.ImageFormat]::Png) }
  finally { $g.Dispose(); $im.Dispose() }
}
function Until([scriptblock]$Check,[int]$Seconds,[string]$Name) {
  $clock = [Diagnostics.Stopwatch]::StartNew()
  while ($clock.Elapsed.TotalSeconds -lt $Seconds) {
    $value = & $Check
    if ($value) { return $value }
    Start-Sleep -Milliseconds 450
  }
  throw "Timed out: $Name"
}
function Catalog {
  try { $text = (& $cli status 2>&1 | Out-String); if ($LASTEXITCODE -eq 0) { return ConvertFrom-Json $text } } catch {}
}
function Test-Item {
  $status = Catalog
  if ($status) { return $status.downloads | Where-Object file -eq 'big.bin' | Select-Object -First 1 }
}
function Call-App([string[]]$ArgList) { Start-Process -FilePath $exe -ArgumentList $ArgList | Out-Null }
function Stop-App { Get-Process sdm -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 2 }
function Mark([string]$Text) { $Text | Add-Content -LiteralPath (Join-Path $Capture 'download-proof.txt'); Write-Host $Text }
$exe = Join-Path $env:LOCALAPPDATA 'Programs\SDM\sdm.exe'
$cli = Join-Path (Split-Path -Parent $exe) 'sdm-cli.exe'
$root = Join-Path $env:RUNNER_TEMP 'sdm-r2-live-fixture'
$src = Join-Path $root 'source'; $dst = Join-Path $root 'received'
New-Item -ItemType Directory -Force $src,$dst | Out-Null
$fixture = Join-Path $src 'big.bin'
$bytes = New-Object byte[] (6MB)
[Random]::new(27).NextBytes($bytes)
[IO.File]::WriteAllBytes($fixture,$bytes)
$expected = (Get-FileHash -LiteralPath $fixture).Hash
$server = $null; $rec = $null
$ws = New-Object -ComObject WScript.Shell
function Open-ReviewApp {
  Stop-App; Hide-Terminals
  $proc = Start-Process -FilePath $exe -PassThru
  Until { $proc.Refresh(); $proc.MainWindowHandle -ne 0 } 35 'app window' | Out-Null
  Until { $null -ne (Catalog) } 20 'app status' | Out-Null
  $ws.AppActivate($proc.Id) | Out-Null
  return $proc
}
function Capture-Dialog([string]$Lang,[string]$Spec) {
  $proc = Open-ReviewApp
  if ($Spec -eq 'move-rename') {
    # A picker needs a selected row; the staged profile contains exactly one completed file.
    $ws.AppActivate($proc.Id) | Out-Null
    $ws.SendKeys('^a')
    Start-Sleep -Milliseconds 350
    $ws.SendKeys('^m')
  } else {
    Call-App @('/show',$Spec)
  }
  Start-Sleep -Milliseconds 1400
  Shot "popup-$Lang-$($Spec -replace ':','-')"
  Stop-App
}
try {
  $server = Start-Process python -WindowStyle Hidden -ArgumentList ('"{0}" "{1}"' -f (Join-Path $PSScriptRoot '..\httpsrv.py'),$src) -PassThru
  Until { try { (Invoke-WebRequest 'http://127.0.0.1:8130/files/big.bin' -Method Head -TimeoutSec 2).StatusCode -eq 200 } catch { $false } } 20 'local HTTP fixture listening' | Out-Null
  foreach ($lang in 'ar','en') {
    Stop-App; Hide-Terminals
    $env:SDM_DATA_DIR = Join-Path $root "profile-$lang"
    New-Item -ItemType Directory -Force $env:SDM_DATA_DIR | Out-Null
    $seed = @{ next_id=1; items=@(); version=2; settings=@{ language=$lang; language_asked=$true; helpers_asked=$true; extension_asked=$true; update_check=$false; drop_target=$false; torrent_dht=$false; torrent_lsd=$false; torrent_upnp=$false; torrent_incoming=$false; show_complete=$true; max_connections=1; automation_api=$true; remote_on=$false } }
    $seed | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath (Join-Path $env:SDM_DATA_DIR 'downloads.json')
    $app = Start-Process -FilePath $exe -PassThru
    Until { $app.Refresh(); $app.MainWindowHandle -ne 0 } 35 'app window' | Out-Null
    Until { $null -ne (Catalog) } 20 'app status' | Out-Null
    Hide-Terminals; $ws.AppActivate($app.Id) | Out-Null
    Shot "app-$lang-idle"
    if ($lang -eq 'ar') {
      try {
      $frames = Join-Path $Capture 'live-frames'
      New-Item -ItemType Directory -Force $frames | Out-Null
      $stop = Join-Path $env:RUNNER_TEMP 'sdm-live-frames-stop'
      Remove-Item -LiteralPath $stop -ErrorAction SilentlyContinue
      $rec = Start-Job -ArgumentList $frames,$stop -ScriptBlock {
        param($frames,$stop)
        $ErrorActionPreference = 'Stop'
        Add-Type -AssemblyName System.Windows.Forms,System.Drawing
        $b = [Windows.Forms.Screen]::PrimaryScreen.Bounds
        $clock = [Diagnostics.Stopwatch]::StartNew()
        $n = 0
        while (!(Test-Path -LiteralPath $stop) -and $clock.Elapsed.TotalSeconds -lt 170) {
          $at = $clock.ElapsedMilliseconds
          $im = [Drawing.Bitmap]::new($b.Width,$b.Height)
          $g = [Drawing.Graphics]::FromImage($im)
          try {
            $g.CopyFromScreen($b.Location,[Drawing.Point]::Empty,$im.Size)
            $im.Save((Join-Path $frames ('frame-{0:00000}-{1:000000}.jpg' -f $n,$at)),[Drawing.Imaging.ImageFormat]::Jpeg)
          } finally { $g.Dispose(); $im.Dispose() }
          $n++
          Start-Sleep -Milliseconds 450
        }
      }
      Until { @(Get-ChildItem $frames -Filter '*.jpg').Count -ge 2 } 8 'live desktop frames' | Out-Null
      } catch { Mark 'UNVERIFIED: desktop recorder did not start; continuing functional checks.' }
      try {
      Call-App @('/d','http://127.0.0.1:8130/slow/big.bin','/p',('"' + $dst + '"'),'/n')
      Until { $i = Test-Item; $i.status -eq 'Downloading' -and $i.downloaded -gt 0 } 25 'live transfer with bytes arriving' | Out-Null
      Call-App @('/show','progress'); Shot 'download-ar-active'
      $i = Until { $v = Test-Item; if ($v.status -eq 'Complete') { $v } } 120 'live transfer completion'
      Shot 'download-ar-completed'
      if ((Get-FileHash -LiteralPath $i.path).Hash -cne $expected) { throw 'Downloaded bytes differ from source fixture' }
      Mark "PASS: installed SDM transferred $($bytes.Length) bytes over HTTP, completed, SHA256=$expected"
      } catch { Mark ('FAIL: download evidence: ' + $_.Exception.Message) }
      if ($rec) { try {
      Start-Sleep -Milliseconds 700
      Set-Content -LiteralPath $stop -Value 'stop'
      Wait-Job -Job $rec -Timeout 15 | Out-Null
      Receive-Job -Job $rec -ErrorAction Stop
      if ($rec.State -ne 'Completed') { throw 'Desktop frame capture did not finish' }
      } catch { Mark 'UNVERIFIED: desktop recorder did not complete; continuing popup checks.' } }
      $ws.SendKeys('{ESC}'); Start-Sleep -Milliseconds 500
      $ws.SendKeys('{ESC}'); Start-Sleep -Milliseconds 500
      foreach ($entry in 'properties','context','checksum','move-rename','delete') {
        Capture-Dialog $lang $entry
      }
    }
    foreach ($entry in 'addurl','about','scheduler','options','batch','find','rss','speedlimit','shortcuts','grabber','gallery','tell-friend','helpers','torrent-settings','menu:0','menu:1','menu:2','menu:3','menu:4') {
      Capture-Dialog $lang $entry
    }
  }
} finally {
  if ($rec) {
    if ($rec.State -eq 'Running') { Set-Content -LiteralPath $stop -Value 'stop'; Wait-Job -Job $rec -Timeout 10 | Out-Null }
    Remove-Job -Job $rec -Force -ErrorAction SilentlyContinue
  }
  if ($server -and -not $server.HasExited) { Stop-Process -Id $server.Id -Force -ErrorAction SilentlyContinue }
  Stop-App
}
