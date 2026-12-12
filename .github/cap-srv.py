# capture test server: /files/<name> instant, /slow/<name>?kbps=N throttled (so progress is visible), /broken (404), /perm (403)
import http.server, socketserver, os, sys, time, urllib.parse
ROOT = sys.argv[1]
class H(http.server.BaseHTTPRequestHandler):
    protocol_version = 'HTTP/1.1'
    def log_message(self, *a): pass
    def do_HEAD(self): self.do_GET()
    def do_GET(self):
        u = urllib.parse.urlparse(self.path); p = urllib.parse.unquote(u.path); q = urllib.parse.parse_qs(u.query)
        if p == '/broken': self.send_response(404); self.send_header('Content-Length','0'); self.end_headers(); return
        if p == '/perm': self.send_response(403); self.send_header('Content-Length','0'); self.end_headers(); return
        if p in ('/v1','/v2'):
            st = 'body{margin:0;background:#fff;font:18px Segoe UI,sans-serif} h2{position:absolute;left:200px;top:30px;margin:0} video{position:absolute;top:100px;background:#000}'
            js = '<script>for(const v of document.querySelectorAll("video[data-f]")){fetch(v.dataset.f).then(r=>r.blob()).then(b=>{v.src=URL.createObjectURL(b)})}</script>'
            if p == '/v1': inner = '<h2>Sample video</h2><video data-f="/files/sample-video.mp4" style="left:200px" width="960" height="540" controls></video><video preload="none" style="display:none"><source src="/files/sample-video.mp4" type="video/mp4"></video>' + js; t = 'Sample video'
            else: inner = '<h2>Two videos</h2><video data-f="/files/sample-video.mp4" style="left:60px" width="800" height="450" controls></video><video data-f="/files/sample-video2.mp4" style="left:900px" width="800" height="450" controls></video><video preload="none" style="display:none"><source src="/files/sample-video.mp4" type="video/mp4" res="540" label="540p" width="960" height="540"></video><video preload="none" style="display:none"><source src="/files/sample-video2.mp4" type="video/mp4" res="540" label="540p" width="960" height="540"></video>' + js; t = 'Two videos'
            body = ('<!doctype html><meta charset=utf-8><title>%s</title><style>%s</style>%s' % (t, st, inner)).encode()
            self.send_response(200); self.send_header('Content-Type','text/html'); self.send_header('Content-Length',str(len(body))); self.end_headers(); self.wfile.write(body); return
        import re
        if p == '/page' or p == '/page.html':
            links = ''.join('<li><a href="/files/%s">%s</a></li>' % (n,n) for n in ('report-sample.pdf','photo-sample.jpg','archive-sample.zip','data-backup.7z','sheet-sample.xlsx','slides-sample.docx','relaxing-tone.mp3'))
            body = ('<html><head><title>SDM sample page</title><meta property="og:video" content="http://127.0.0.1:8140/files/sample-video.mp4"><meta property="og:video:type" content="video/mp4"></head><body style="font:20px sans-serif"><h1>Sample files</h1><ul>%s</ul><video controls width="640" src="/files/sample-video.mp4"></video></body></html>' % links).encode()
            self.send_response(200); self.send_header('Content-Type','text/html'); self.send_header('Content-Length',str(len(body))); self.end_headers(); self.wfile.write(body); return
        if p == '/feed.xml':
            items = ''.join('<item><title>%s</title><link>http://127.0.0.1:8140/files/%s</link><guid>%s</guid><enclosure url="http://127.0.0.1:8140/files/%s" length="1" type="application/octet-stream"/></item>' % (n,n,n,n) for n in ('report-sample.pdf','photo-sample.jpg','archive-sample.zip'))
            body = ('<?xml version="1.0"?><rss version="2.0"><channel><title>SDM sample feed</title><link>http://127.0.0.1:8140/</link><description>demo</description>%s</channel></rss>' % items).encode()
            self.send_response(200); self.send_header('Content-Type','application/rss+xml'); self.send_header('Content-Length',str(len(body))); self.end_headers(); self.wfile.write(body); return
        m = re.match(r'^/files/(img|photo)-(\d+)\.jpg$', p)
        if m: p = '/files/photo-sample.jpg'
        slow = p.startswith('/slow/')
        name = p.split('/',2)[2] if (slow or p.startswith('/files/')) else None
        f = os.path.join(ROOT, name) if name else None
        if not f or not os.path.isfile(f): self.send_response(404); self.send_header('Content-Length','0'); self.end_headers(); return
        size = os.path.getsize(f); start, end, code = 0, size-1, 200
        r = self.headers.get('Range')
        if r and r.startswith('bytes='):
            a,_,b = r[6:].partition('-'); start = int(a) if a else 0; end = int(b) if b else size-1; code = 206
        self.send_response(code); self.send_header('Content-Type','application/octet-stream'); self.send_header('Accept-Ranges','bytes')
        self.send_header('Content-Length', str(end-start+1))
        if code == 206: self.send_header('Content-Range', f'bytes {start}-{end}/{size}')
        self.end_headers()
        kbps = int(q.get('kbps',['300'])[0]) if slow else 0
        chunk = 16384; delay = chunk/(kbps*1024) if kbps else 0
        with open(f,'rb') as fh:
            fh.seek(start); left = end-start+1
            while left > 0:
                d = fh.read(min(chunk,left))
                if not d: break
                try: self.wfile.write(d)
                except Exception: return
                left -= len(d)
                if delay: time.sleep(delay)
class T(socketserver.ThreadingMixIn, http.server.HTTPServer): daemon_threads = True
T(('127.0.0.1', 8140), H).serve_forever()
