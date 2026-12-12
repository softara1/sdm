# Benchmark server for download-manager tests. Loopback only. Stdlib only.
# /big  = 1 GiB   /small = 100 KiB   /flaky = 200 MiB throttled + random stalls + drops
# All bodies are deterministic (byte i = i*31+7 mod 256 pattern blocks) so SHA-256 is checkable.
# Supports Range (needed for multi-connection and resume). Logs first-request time to req.log.
import http.server, socketserver, time, random, hashlib, sys
SIZES = {"/big": 1 << 30, "/small": 100 * 1024, "/flaky": 200 << 20}
BLK = bytes((i * 31 + 7) & 255 for i in range(1 << 16))
def chunk(off, n):
    s = off % len(BLK); out = (BLK[s:] + BLK * ((n // len(BLK)) + 2))[:n]; return out
class H(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"
    def log_message(self, *a): pass
    def do_HEAD(self): self.do_GET(head=True)
    def do_GET(self, head=False):
        p = self.path.split("?")[0]
        if p not in SIZES: self.send_error(404); return
        size = SIZES[p]; a, b, code = 0, size - 1, 200
        r = self.headers.get("Range")
        if r and r.startswith("bytes="):
            x, y = r[6:].split("-"); a = int(x or 0); b = int(y) if y else size - 1; code = 206
        with open("req.log", "a") as f: f.write(f"{time.time():.4f} {p} {r or '-'}\n")
        self.send_response(code); self.send_header("Accept-Ranges", "bytes")
        self.send_header("Content-Length", str(b - a + 1))
        if code == 206: self.send_header("Content-Range", f"bytes {a}-{b}/{size}")
        self.send_header("Content-Type", "application/octet-stream"); self.end_headers()
        if head: return
        pos = a; flaky = p == "/flaky"; sent_here = 0
        try:
            while pos <= b:
                n = min(65536, b - pos + 1)
                self.wfile.write(chunk(pos, n)); pos += n; sent_here += n
                if flaky:
                    time.sleep(0.04)  # ~1.6 MB/s per connection
                    if random.random() < 0.002: time.sleep(random.uniform(0.5, 2.0))  # stall
                    if random.random() < 0.0015: self.connection.close(); return        # drop
        except (BrokenPipeError, ConnectionResetError, OSError): pass
class S(socketserver.ThreadingMixIn, http.server.HTTPServer): daemon_threads = True; allow_reuse_address = True
if __name__ == "__main__":
    port = int(sys.argv[1]) if len(sys.argv) > 1 else 8140
    S(("127.0.0.1", port), H).serve_forever()
