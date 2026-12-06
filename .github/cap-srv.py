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
