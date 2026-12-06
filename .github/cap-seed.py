import sys, os, time, hashlib, threading, http.server, socketserver, urllib.parse
import libtorrent as lt
d=sys.argv[1]; os.makedirs(d,exist_ok=True)
fn=os.path.join(d,'open-sample-pack.bin')
if not os.path.exists(fn):
    with open(fn,'wb') as f:
        for i in range(40): f.write(os.urandom(1024*1024))
fs=lt.file_storage(); lt.add_files(fs,fn)
t=lt.create_torrent(fs,piece_size=262144); t.add_tracker('http://127.0.0.1:8141/announce'); t.set_creator('capture')
lt.set_piece_hashes(t,d)
tf=os.path.join(d,'open-sample-pack.torrent')
open(tf,'wb').write(lt.bencode(t.generate()))
ses=lt.session({'listen_interfaces':'127.0.0.1:6881','enable_dht':False,'enable_lsd':False,'allow_multiple_connections_per_ip':True,'upload_rate_limit':int(sys.argv[2]) if len(sys.argv)>2 else 300000})
info=lt.torrent_info(tf)
h=ses.add_torrent({'ti':info,'save_path':d,'flags':lt.torrent_flags.seed_mode})
def benc(peers):
    return b'd8:intervali30e5:peers%d:%se'%(len(peers),peers)
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        peers=bytes([127,0,0,1])+(6881).to_bytes(2,'big')
        b=benc(peers); self.send_response(200); self.send_header('Content-Length',str(len(b))); self.end_headers(); self.wfile.write(b)
    def log_message(self,*a): pass
socketserver.TCPServer.allow_reuse_address=True
threading.Thread(target=lambda: socketserver.TCPServer(('127.0.0.1',8141),H).serve_forever(),daemon=True).start()
print('seeding',tf,flush=True)
while True: time.sleep(1)
