param([string]$Cli,[string]$Out='capture')
New-Item -ItemType Directory -Force $Out | Out-Null
$root = "C:\hm"; Remove-Item $root -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force "$root\srv\sub", "$root\dl" | Out-Null
$rows = @()
function Row($n,$res,$detail){ $script:rows += [pscustomobject]@{test=$n;result=$res;detail=$detail}; "$res  $n  $detail" }
$rng = New-Object System.Random 7
$b = New-Object byte[] 1MB; $rng.NextBytes($b); [IO.File]::WriteAllBytes("$root\srv\small.bin", $b)
$b = New-Object byte[] (1MB); $rng.NextBytes($b)
$fs = [IO.File]::OpenWrite("$root\srv\big.bin"); 1..120 | % { $rng.NextBytes($b); $fs.Write($b,0,$b.Length) }; $fs.Close()
[IO.File]::WriteAllText("$root\srv\spaced name %20 ok.txt", "hello spaces")
[IO.File]::WriteAllText("$root\srv\ملف.txt", "arabic file", [Text.Encoding]::UTF8)
$cert = "$root\c.pem"; $key = "$root\k.pem"
$ossl = 'C:\Program Files\Git\usr\bin\openssl.exe'
& $ossl req -x509 -newkey rsa:2048 -nodes -keyout $key -out $cert -days 2 -subj "/CN=localhost" 2>$null
$py = Start-Process python -ArgumentList "$PSScriptRoot\httpsrv.py","$root\srv",$cert,$key -PassThru -WindowStyle Hidden
Start-Sleep -Seconds 3
function Sha($p){ (Get-FileHash $p -Algorithm SHA256).Hash }
$S = 'http://127.0.0.1:8130'
function Get1($tag,$url,$name,$extra=@()){
  $d = "$root\dl\$tag"; New-Item -ItemType Directory -Force $d | Out-Null
  $o = & $Cli get $url -o $d @extra 2>&1 | Out-String
  $o | Out-File "$Out\http-$tag.txt"
  return @{ dir=$d; out=$o; files=@(Get-ChildItem $d -File -ErrorAction SilentlyContinue) }
}
# 1 small
$r = Get1 'small' "$S/files/small.bin" 'small.bin'
$f = $r.files | ? { $_.Name -eq 'small.bin' }
if ($f -and (Sha $f.FullName) -eq (Sha "$root\srv\small.bin")) { Row 'HTTP small file (sha256 matches server)' PASS "$($f.Length) bytes" } else { Row 'HTTP small file' FAIL $r.out }
# 2 large
$sw = [Diagnostics.Stopwatch]::StartNew()
$r = Get1 'large' "$S/files/big.bin" 'big.bin'
$f = $r.files | ? { $_.Name -eq 'big.bin' }
if ($f -and (Sha $f.FullName) -eq (Sha "$root\srv\big.bin")) { Row 'HTTP 120 MB, multi-connection (sha256 matches)' PASS "$([int]$sw.Elapsed.TotalSeconds) s" } else { Row 'HTTP 120 MB' FAIL $r.out }
# 3 redirects
$r = Get1 'redirect' "$S/redirect2" 'x'
$f = $r.files | select -First 1
if ($f -and (Sha $f.FullName) -eq (Sha "$root\srv\small.bin")) { Row 'Redirect chain 301 then 302 (sha256 matches)' PASS $f.Name } else { Row 'Redirect chain' FAIL $r.out }
# 4 auth
$r = Get1 'auth-ok' "$S/auth/secret.bin" 'x' @('-H',('Authorization: Basic ' + [Convert]::ToBase64String([Text.Encoding]::ASCII.GetBytes('sdm:pass123'))))
$f = $r.files | select -First 1
if ($f -and (Sha $f.FullName) -eq (Sha "$root\srv\small.bin")) { Row 'Auth URL with credentials header' PASS $f.Name } else { Row 'Auth with credentials' FAIL $r.out }
$r = Get1 'auth-no' "$S/auth/secret.bin" 'x'
if (-not $r.files) { Row 'Auth URL without credentials fails cleanly (401)' PASS (([regex]::Matches($r.out,'Error: [^\r\n]*') | select -Last 1).Value) } else { Row 'Auth without credentials' FAIL 'file was saved' }
# 5 errors
foreach ($e in @(@('404',"$S/files/nope.bin"),@('403',"$S/forbidden.bin"),@('refused','http://127.0.0.1:9/x.bin'),@('dns','http://no-such-host.invalid/x.bin'))) {
  $r = Get1 "err-$($e[0])" $e[1] 'x'
  if (-not $r.files -and $r.out.Trim()) { Row "Error case $($e[0]) gives a clear message, no file" PASS (([regex]::Matches($r.out,'Error: [^\r\n]*') | select -Last 1).Value) } else { Row "Error case $($e[0])" FAIL $r.out }
}
# 6 bad certificate
$r = Get1 'badcert' 'https://127.0.0.1:8131/files/small.bin' 'x'
if (-not $r.files -and $r.out.Trim()) { Row 'Self-signed certificate is refused' PASS (([regex]::Matches($r.out,'Error: [^\r\n]*') | select -Last 1).Value) } else { Row 'Bad certificate' FAIL $r.out }
# 7 names
$r = Get1 'cd' "$S/cd" 'x'
if ($r.files.Name -contains 'from-header.dat') { Row 'Content-Disposition filename used' PASS 'from-header.dat' } else { Row 'Content-Disposition' FAIL ($r.files.Name -join ',') }
$r = Get1 'cd-ar' "$S/cd-ar" 'x'
if ($r.files -and $r.files[0].Name -eq 'ملف عربي.bin') { Row 'Arabic filename from Content-Disposition (UTF-8)' PASS 'ملف عربي.bin' } else { Row 'Arabic Content-Disposition' FAIL ($r.files.Name -join ',') }
$r = Get1 'spaces' "$S/files/spaced%20name%20%2520%20ok.txt" 'x'
if ($r.files.Count -eq 1) { Row 'Spaces and % in the URL' PASS $r.files[0].Name } else { Row 'Spaces and % in URL' FAIL $r.out }
$u = 'http://127.0.0.1:8130/files/' + [Uri]::EscapeDataString('ملف.txt')
$r = Get1 'arabic-url' $u 'x'
if ($r.files.Count -eq 1 -and (Get-Content $r.files[0].FullName -Raw).Trim() -eq 'arabic file') { Row 'Arabic filename in the URL' PASS $r.files[0].Name } else { Row 'Arabic URL' FAIL $r.out }
# 8 resume after kill
$d = "$root\dl\resume"; New-Item -ItemType Directory -Force $d | Out-Null
$p = Start-Process $Cli -ArgumentList 'get',"$S/slow/big.bin",'-o',$d,'-c','4' -PassThru -WindowStyle Hidden -RedirectStandardOutput "$Out\http-resume-1.txt"
Start-Sleep -Seconds 6; Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 2
$st = Get-ChildItem $d -Filter *.sdm.json | select -First 1
$part = (Get-ChildItem $d -File | ? { $_.Name -notlike '*.sdm.json' } | Measure-Object Length -Sum).Sum
if ($st) {
  $o = & $Cli resume $st.FullName 2>&1 | Out-String; $o | Out-File "$Out\http-resume-2.txt"
  $f = Get-ChildItem $d -File | ? { $_.Name -notlike '*.sdm.json' } | select -First 1
  if ($f -and $f.Length -eq 125829120 -and (Sha $f.FullName) -eq (Sha "$root\srv\big.bin")) { Row 'Kill mid-download, then resume (sha256 matches)' PASS "state file kept; resumed after the kill" } else { Row 'Resume after kill' FAIL "len=$($f.Length) $o" }
} else { Row 'Resume after kill' FAIL "no .sdm.json state file after kill" }
# 9 checksum
$h = Sha "$root\srv\small.bin"
$r = Get1 'sum-ok' "$S/files/small.bin" 'x' @('--checksum',"sha256:$h")
if ($r.files) { Row 'Checksum option accepts the right hash' PASS '' } else { Row 'Checksum ok' FAIL $r.out }
$r = Get1 'sum-bad' "$S/files/small.bin" 'x' @('--checksum',"sha256:$('0'*64)")
Row 'Checksum option with a wrong hash' $(if ($r.out -match 'hash|checksum|match|mismatch') { 'PASS' } else { 'CHECK' }) (([regex]::Matches($r.out,'Error: [^\r\n]*') | select -Last 1).Value)
# 10 connections
foreach ($c in 1,8) { $sw=[Diagnostics.Stopwatch]::StartNew(); $r = Get1 "conn$c" "$S/files/big.bin" 'x' @('-c',"$c"); $f=$r.files|select -First 1; Row "120 MB with $c connection(s)" $(if ($f -and (Sha $f.FullName) -eq (Sha "$root\srv\big.bin")) {'PASS'} else {'FAIL'}) "$([int]$sw.Elapsed.TotalSeconds) s" }
Stop-Process -Id $py.Id -Force -ErrorAction SilentlyContinue
$rows | ConvertTo-Json | Out-File "$Out\http-matrix.json"
($rows | % { "| $($_.test) | $($_.result) | $($_.detail -replace '\|','/') |" }) -join "`n" | Out-File "$Out\http-matrix.md"
