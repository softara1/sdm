import http.server, socketserver, os, sys, base64, ssl, time, hashlib, threading, urllib.parse
ROOT = sys.argv[1]
class H(http.server.BaseHTTPRequestHandler):
    protocol_version = 'HTTP/1.1'
    def log_message(self, *a): pass
    def send_file(self, path, name=None, slow=0, disp=None, ctype='application/octet-stream'):
        size = os.path.getsize(path)
        rng = self.headers.get('Range')
        start, end, code = 0, size - 1, 200
        if rng and rng.startswith('bytes='):
            a, _, b = rng[6:].partition('-')
            start = int(a) if a else 0
            end = int(b) if b else size - 1
            code = 206
        self.send_response(code)
        self.send_header('Content-Type', ctype)
        self.send_header('Accept-Ranges', 'bytes')
        self.send_header('Content-Length', str(end - start + 1))
        if code == 206: self.send_header('Content-Range', f'bytes {start}-{end}/{size}')
        if disp: self.send_header('Content-Disposition', disp)
        self.end_headers()
        with open(path, 'rb') as f:
            f.seek(start); left = end - start + 1
            while left > 0:
                chunk = f.read(min(65536, left))
                if not chunk: break
                try: self.wfile.write(chunk)
                except Exception: return
                left -= len(chunk)
                if slow: time.sleep(slow)
    def do_HEAD(self): self.do_GET()
    def do_GET(self):
        p = urllib.parse.unquote(self.path.split('?')[0])
        if p == '/redirect': self.send_response(302); self.send_header('Location', '/files/small.bin'); self.send_header('Content-Length','0'); self.end_headers(); return
        if p == '/redirect2': self.send_response(301); self.send_header('Location', '/redirect'); self.send_header('Content-Length','0'); self.end_headers(); return
        if p == '/auth/secret.bin':
            if self.headers.get('Authorization') != 'Basic ' + base64.b64encode(b'sdm:pass123').decode():
                self.send_response(401); self.send_header('WWW-Authenticate', 'Basic realm="sdm"'); self.send_header('Content-Length','0'); self.end_headers(); return
            return self.send_file(os.path.join(ROOT, 'small.bin'))
        if p == '/forbidden.bin': self.send_response(403); self.send_header('Content-Length','0'); self.end_headers(); return
        if p == '/cd': return self.send_file(os.path.join(ROOT, 'small.bin'), disp='attachment; filename="from-header.dat"')
        if p == '/cd-ar': return self.send_file(os.path.join(ROOT, 'small.bin'), disp="attachment; filename*=UTF-8''%D9%85%D9%84%D9%81%20%D8%B9%D8%B1%D8%A8%D9%8A.bin")
        if p in ('/slow/big.bin','/slow/second.bin','/slow/third.bin'): return self.send_file(os.path.join(ROOT, p.split('/')[-1]), slow=0.5)
        if p.startswith('/vslow/'): return self.send_file(os.path.join(ROOT, 'big.bin'), slow=4.0)
        if p.startswith('/files/'):
            f = os.path.join(ROOT, p[7:])
            if os.path.isfile(f): return self.send_file(f)
        self.send_response(404); self.send_header('Content-Length','0'); self.end_headers()
class T(socketserver.ThreadingMixIn, http.server.HTTPServer): daemon_threads = True
def run(port, tls=None):
    s = T(('127.0.0.1', port), H)
    if tls:
        c = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER); c.load_cert_chain(*tls); s.socket = c.wrap_socket(s.socket, server_side=True)
    s.serve_forever()
threading.Thread(target=run, args=(8130,), daemon=True).start()
if len(sys.argv) > 3: threading.Thread(target=run, args=(8131, (sys.argv[2], sys.argv[3])), daemon=True).start()
while True: time.sleep(3600)
