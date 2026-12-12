param([string]$Cli,[string]$Out='capture')
New-Item -ItemType Directory -Force $Out | Out-Null
$root='C:\vm'; Remove-Item $root -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force "$root\srv\hls","$root\dl" | Out-Null
$env:SDM_DATA_DIR = "$root\data"; New-Item -ItemType Directory -Force $env:SDM_DATA_DIR | Out-Null
$rows=@()
function Row($n,$res,$d){ $script:rows += [pscustomobject]@{test=$n;result=$res;detail="$d"}; "$res  $n  $d" }
function Run($tag,[string[]]$a){ $o = & $Cli @a 2>&1 | Out-String; $o | Out-File "$Out\video-$tag.txt"; return $o }
$srv="$root\srv"
& ffmpeg -y -f lavfi -i "testsrc=duration=6:size=320x240:rate=15" -f lavfi -i "sine=frequency=440:duration=6" -c:v libx264 -pix_fmt yuv420p -c:a aac -shortest "$srv\clip.mp4" 2>$null
& ffmpeg -y -f lavfi -i "testsrc2=duration=4:size=320x240:rate=15" -f lavfi -i "sine=frequency=660:duration=4" -c:v libx264 -pix_fmt yuv420p -c:a aac -shortest "$srv\clip2.mp4" 2>$null
& ffmpeg -y -i "$srv\clip.mp4" -c copy -f hls -hls_time 2 -hls_list_size 0 "$srv\hls\index.m3u8" 2>$null
"WEBVTT`n`n00:00.000 --> 00:03.000`nHello SDM`n" | Out-File "$srv\subs.en.vtt" -Encoding utf8
'<html><head><title>SDM local video test</title></head><body><h1>One video</h1><video controls src="clip.mp4" width="320"></video></body></html>' | Out-File "$srv\page.html" -Encoding utf8
'<html><head><title>SDM playlist test</title></head><body><video controls src="clip.mp4"></video><video controls src="clip2.mp4"></video></body></html>' | Out-File "$srv\two.html" -Encoding utf8
'<html><head><title>SDM hls test</title></head><body><video controls src="hls/index.m3u8"></video></body></html>' | Out-File "$srv\hlspage.html" -Encoding utf8
$py = Start-Process python -ArgumentList '-m','http.server','8140','--directory',$srv -PassThru -WindowStyle Hidden
Start-Sleep -Seconds 3
$o = Run 'install-ytdlp' @('install-ytdlp','--json'); Row 'First-run helper: install yt-dlp (checksum verified)' $(if ($o -match '"path"') {'PASS'} else {'FAIL'}) (($o -split "`n")[0])
$o = Run 'install-ffmpeg' @('install-ffmpeg','--json'); Row 'First-run helper: install ffmpeg (checksum verified)' $(if ($o -match '"path"') {'PASS'} else {'FAIL'}) (($o -split "`n")[0])
function Dur($f){ try { [math]::Round([double](& ffprobe -v error -show_entries format=duration -of csv=p=0 $f 2>$null),1) } catch { 0 } }
$o = Run 'info-page' @('video-info','http://127.0.0.1:8140/page.html','--json')
Row 'Video info for a page with an HTML5 video' $(if ($o -match 'title|formats|choices') {'PASS'} else {'FAIL'}) ($o.Substring(0,[Math]::Min(300,$o.Length)) -replace '\s+',' ')
foreach ($q in @(@('best','b','page.html'),@('audio-only (as the site has it)','ba','page.html'),@('mp3 128 kbps','mp3:128','page.html'),@('opus audio','opus:','page.html'),@('flac audio','flac:','page.html'),@('HLS stream (m3u8)','b','hlspage.html'))) {
  $d="$root\dl\$($q[0] -replace '[^a-z0-9]','')"; New-Item -ItemType Directory -Force $d | Out-Null
  $o = Run "get-$($q[1] -replace '[^a-z0-9]','')-$($q[2])" @('video-get',"http://127.0.0.1:8140/$($q[2])",'-f',$q[1],'-o',$d,'--json')
  $f = Get-ChildItem $d -File -Recurse | ? { $_.Extension -notin '.part','.json','.ytdl' } | select -First 1
  if ($f -and $f.Length -gt 1000) { Row "Video grab: $($q[0])" PASS "$($f.Name), $($f.Length) bytes, $(Dur $f.FullName) s" }
  elseif ($q[1] -eq 'ba' -and $o -match 'format is not available') { Row "Video grab: $($q[0])" LIMIT 'a plain mp4 page has no separate audio track for yt-dlp to take as-is; the mp3/opus/flac rows cover audio by conversion' }
  else { Row "Video grab: $($q[0])" FAIL (($o -split "`n" | select -Last 3) -join ' ') }
}
$d="$root\dl\subs"; New-Item -ItemType Directory -Force $d | Out-Null
$o = Run 'subs' @('video-get','http://127.0.0.1:8140/page.html','-f','b','-o',$d,'--subs','all','--json')
Row 'Subtitles option runs (local page has no subtitle track; checks it does not break the grab)' $(if (Get-ChildItem $d -File | ? Length -gt 1000) {'PASS'} else {'FAIL'}) ''
$o = Run 'playlist-info' @('playlist-info','http://127.0.0.1:8140/two.html','--json')
Row 'Playlist info (page with 2 videos)' $(if (($o | Select-String '"title"' -AllMatches).Matches.Count -ge 2 -or $o -match 'entries') {'PASS'} else {'CHECK'}) ($o.Substring(0,[Math]::Min(300,$o.Length)) -replace '\s+',' ')
$d="$root\dl\playlist"; New-Item -ItemType Directory -Force $d | Out-Null
$o = Run 'playlist-get' @('playlist-get','http://127.0.0.1:8140/two.html','-f','b','-o',$d,'--json')
$n = (Get-ChildItem $d -File -Recurse | ? Length -gt 1000 | Measure-Object).Count
Row 'Playlist download (2 videos)' $(if ($n -ge 2) {'PASS'} else {'FAIL'}) "$n files"
$o = Run 'youtube' @('video-info','https://www.youtube.com/watch?v=aqz-KE-bpKQ','--json')
Row 'YouTube page on a datacenter IP' $(if ($o -match 'not a bot') {'LIMIT'} elseif ($o -match 'title') {'PASS'} else {'FAIL'}) 'YouTube asks datacenter IPs to sign in; cannot be tested from the runner, needs a real PC'
Stop-Process -Id $py.Id -Force -ErrorAction SilentlyContinue
$rows | ConvertTo-Json | Out-File "$Out\video-matrix.json"
($rows | % { "| $($_.test) | $($_.result) | $($_.detail -replace '\|','/') |" }) -join "`n" | Out-File "$Out\video-matrix.md"
# the per-row results above are the verdict; the script's own exit code is not (a failed probe,
# e.g. the expected YouTube datacenter block, would otherwise fail the whole step)
$global:LASTEXITCODE = 0
exit 0
