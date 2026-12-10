import http.server, socketserver, os, sys, time, threading, urllib.parse
ROOT = sys.argv[1]
SIZE_FILE = os.path.join(ROOT, 'big.bin')
ETAG = '"fixed-etag-1"'
LM = 'Wed, 01 Jan 2026 00:00:00 GMT'
class H(http.server.BaseHTTPRequestHandler):
    protocol_version = 'HTTP/1.1'
    def log_message(self, *a):
        with open(os.path.join(ROOT, 'access.log'), 'a') as f: f.write(f"{time.strftime('%H:%M:%S')} {self.command} {self.path} range={self.headers.get('Range')} referer={self.headers.get('Referer')}\n")
    def expired(self, tok):
        try: return tok in open(os.path.join(ROOT, 'expired.txt')).read().split()
        except Exception: return False
    def do_HEAD(self): self.do_GET()
    def do_GET(self):
        p = urllib.parse.unquote(self.path.split('?')[0])
        if p == '/page.html':
            b = b'<html><body>source page</body></html>'
            self.send_response(200); self.send_header('Content-Type', 'text/html'); self.send_header('Content-Length', str(len(b))); self.end_headers(); self.wfile.write(b); return
        parts = p.strip('/').split('/')
        if len(parts) == 3 and parts[0] == 'tok' and parts[2] == 'big.bin':
            if self.expired(parts[1]):
                self.send_response(403); self.send_header('Content-Length', '0'); self.end_headers(); return
            size = os.path.getsize(SIZE_FILE)
            rng = self.headers.get('Range'); start, end, code = 0, size - 1, 200
            if rng and rng.startswith('bytes='):
                a, _, b = rng[6:].partition('-'); start = int(a) if a else 0; end = int(b) if b else size - 1; code = 206
            self.send_response(code)
            self.send_header('Content-Type', 'application/octet-stream'); self.send_header('Accept-Ranges', 'bytes')
            self.send_header('ETag', ETAG); self.send_header('Last-Modified', LM)
            self.send_header('Content-Length', str(end - start + 1))
            if code == 206: self.send_header('Content-Range', f'bytes {start}-{end}/{size}')
            self.end_headers()
            if self.command == 'HEAD': return
            with open(SIZE_FILE, 'rb') as f:
                f.seek(start); left = end - start + 1
                while left > 0:
                    chunk = f.read(min(65536, left))
                    if not chunk: break
                    try: self.wfile.write(chunk)
                    except Exception: return
                    left -= len(chunk); time.sleep(1.0 if parts[1] == 'AAA' else 0.02)
            return
        self.send_response(404); self.send_header('Content-Length', '0'); self.end_headers()
class T(socketserver.ThreadingMixIn, http.server.HTTPServer): daemon_threads = True
threading.Thread(target=lambda: T(('127.0.0.1', 8130), H).serve_forever(), daemon=True).start()
while True: time.sleep(3600)
