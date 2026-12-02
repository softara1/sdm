// Local file server for the Munazzil tests (127.0.0.1 only).
// Logs every GET with its Range header, the bytes sent and whether the
// response finished or was cut. big.bin is throttled per connection and its
// served-byte total is written to a progress file so the test can cut the app
// by progress, not by a timer.
const http = require('http'), fs = require('fs'), path = require('path');
const [dir, portS, logf, progf] = process.argv.slice(2);
let total = 0;
http.createServer((req, res) => {
  const name = path.basename(decodeURIComponent(req.url.split('?')[0]));
  const f = path.join(dir, name);
  if (!fs.existsSync(f)) { res.writeHead(404); return res.end('nf'); }
  const size = fs.statSync(f).size;
  let start = 0, end = size - 1, code = 200;
  const m = /bytes=(\d*)-(\d*)/.exec(req.headers.range || '');
  if (m) { if (m[1] !== '') start = parseInt(m[1], 10); if (m[2] !== '') end = Math.min(parseInt(m[2], 10), size - 1); code = 206; }
  const h = { 'Accept-Ranges': 'bytes', 'Content-Type': name.endsWith('.page') ? 'text/html; charset=utf-8' : 'application/octet-stream', 'Content-Length': end - start + 1 };
  if (code === 206) h['Content-Range'] = `bytes ${start}-${end}/${size}`;
  res.writeHead(code, h);
  if (req.method === 'HEAD') return res.end();
  const slow = name === 'big.bin' || name === 'slow-video.mp4';
  const fd = fs.openSync(f, 'r');
  let pos = start, sent = 0, stopped = false;
  res.on('close', () => {
    stopped = true;
    try { fs.closeSync(fd); } catch (e) {}
    fs.appendFileSync(logf, `${name} range=${req.headers.range || '-'} sent=${sent} ${res.writableEnded ? 'finished' : 'aborted'}\n`);
  });
  const next = () => {
    if (stopped) return;
    if (pos > end) return res.end();
    const n = Math.min(slow ? 16384 : 1048576, end - pos + 1);
    const b = Buffer.alloc(n);
    fs.readSync(fd, b, 0, n, pos);
    pos += n; sent += n;
    if (slow) { total += n; fs.writeFileSync(progf, String(total)); }
    if (!res.write(b)) res.once('drain', () => setTimeout(next, slow ? 50 : 0)); else setTimeout(next, slow ? 50 : 0);
  };
  next();
}).listen(parseInt(portS, 10), '127.0.0.1');
