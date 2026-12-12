import pathlib, tempfile, subprocess as sp, os, json, time, threading, http.server, signal, sys
from PIL import Image,ImageGrab
BIN = pathlib.Path(sys.argv[1]).resolve()
OUT = pathlib.Path(sys.argv[2]).resolve()
OUT.mkdir(parents=True, exist_ok=True)
class Http(http.server.BaseHTTPRequestHandler):
 def log_message(self, fmt,*args): pass
 def do_HEAD(self): self.send(False)
 def do_GET(self): self.send(True)
 def send(self,body):
  total=64*1024*1024 if self.path.startswith('/active') else 4*1024*1024
  low=0; high=total-1
  if r:=self.headers.get('Range'):
   lo,hi=r.removeprefix('bytes=').split('-',1);low=int(lo or 0);high=min(int(hi or high),high)
  self.send_response(206 if r else 200);self.send_header('Accept-Ranges','bytes');self.send_header('Content-Length',str(high-low+1));self.send_header('Content-Type','application/octet-stream')
  if r: self.send_header('Content-Range',f'bytes {low}-{high}/{total}')
  self.end_headers()
  if body:
   try:
    while low<=high:
     size=min(32*1024,high-low+1); self.wfile.write(bytes(size)); low+=size
     if self.path.startswith('/active'):time.sleep(.09)
   except (BrokenPipeError,ConnectionResetError):pass

def run():
 root=pathlib.Path(tempfile.mkdtemp(prefix='sdm-ref-linux-')); print(root,flush=True)
 log=(root/'application.log').open('w+')
 xlog=(root/'x.log').open('w+')
 x=sp.Popen(['Xvfb',':138','-screen','0','1440x1000x24','-nolisten','tcp','-noreset'],stdout=xlog,stderr=xlog)
 tmp=root/'home';tmp.mkdir(); d=root/'data';d.mkdir(); files=tmp/'Downloads';files.mkdir()
 env=dict(os.environ,DISPLAY=':138',SDM_DATA_DIR=str(d),SDM_REFERENCE_UI='1',SDM_ZOOM='1',SDM_OFFSCREEN='1',SDM_OFFSCREEN_AT='40,35',LIBGL_ALWAYS_SOFTWARE='1',HOME=str(tmp),XDG_CONFIG_HOME=str(tmp/'config'),XDG_DATA_HOME=str(tmp/'data'),XDG_CACHE_HOME=str(tmp/'cache'))
 srv=http.server.ThreadingHTTPServer(('127.0.0.1',0),Http); threading.Thread(target=srv.serve_forever,daemon=True).start(); url=f'http://127.0.0.1:{srv.server_port}'
 def item(id,name,state,total,have):
  if state=='Complete':(files/name).touch()
  return dict(id=id,url=f'{url}/{name}',file_name=name,dest=str(files/name),size=total,downloaded=have,status=state,category='General',description='',last_try=None,error=None,resumable=True)
 rows=[item(1,'guide.pdf','Complete',8388608,8388608),item(2,'archive.zip','Stopped',26214400,6619136),dict(item(3,'active-video.mp4','Queued',67108864,0),url=url+'/active-video.mp4'),dict(item(4,'active-dataset.bin','Queued',67108864,0),url=url+'/active-dataset.bin')]
 data=d/'downloads.json';data.write_text(json.dumps(dict(next_id=5,items=rows,version=2,settings=dict(language=os.environ.get('TEST_LANG','ar'),language_asked=True,helpers_asked=True,extension_asked=True,update_check=False,dark_mode_support=False,drop_target=False,torrent_dht=False,torrent_lsd=False,torrent_upnp=False,torrent_incoming=False,automation_api=True,remote_on=False,show_progress=False,show_complete=False))))
 def xd(*args,check=True):return sp.run(['xdotool',*map(str,args)],env=env,capture_output=True,encoding='utf-8',check=check).stdout.strip()
 def snap(wid,name):
  out=str(OUT / f'{name}.png');coords=xd('getwindowgeometry','--shell',wid); g={k:int(v) for line in coords.splitlines() if '=' in line for k,v in [line.split('=',1)]}; ImageGrab.grab(bbox=(g['X'],g['Y'],g['X']+g['WIDTH'],g['Y']+g['HEIGHT']),xdisplay=':138').save(out); print(name,Image.open(out).size,flush=True)
 def query(pattern): return xd('search','--onlyvisible','--name',pattern,check=False).splitlines()
 app=None
 try:
  time.sleep(.7); app=sp.Popen([BIN],env=env,stdout=log,stderr=log,start_new_session=True)
  for _ in range(50):
   time.sleep(.3); win=query('.*1\\.0\\.2');
   if win:break
   if app.poll() is not None:raise RuntimeError(f'app exit {app.returncode}')
  if not win:raise RuntimeError('no display window')
  wid=win[0];xd('windowfocus',wid,check=False);time.sleep(2)
  def cli(*args):return sp.check_output([BIN,'--cli',*map(str,args)],env=env,encoding='utf-8',timeout=8)
  print('START',cli('start',3,4),flush=True)
  if os.environ.get('TEST_REFERENCE_SIZE')=='1':
   xd('windowsize',wid,1252,781); xd('mousemove','--window',wid,12,12); time.sleep(6); snap(wid,'SDM-refined-Reference-Size-Linux'); print('PAUSE',cli('pause',3,4)); return
  xd('mousemove','--window',wid,555,580); time.sleep(6); snap(wid,'SDM-reference-Arabic-Linux' if os.environ.get('TEST_LANG','ar')=='ar' else 'SDM-reference-English-Linux')
  if os.environ.get('TEST_LANG','ar')!='ar':
   print('PAUSE',cli('pause',3,4)); return
  xd('mousemove','--window',wid,80,186,'click',1);time.sleep(.6);snap(wid,'SDM-reference-Filter-Linux')
  xd('mousemove','--window',wid,80,145,'click',1);time.sleep(.4)
  xd('mousemove','--window',wid,630,44,'click',1);xd('type','--clearmodifiers',url+'/add-proof.bin');xd('key','Return');time.sleep(2)
  visible=query('.*'); print('WINDOWS',[(v,xd('getwindowname',v,check=False)) for v in visible],flush=True)
  dialogs=[v for v in visible if v!=wid and ('عنوان' in xd('getwindowname',v,check=False) or 'Address' in xd('getwindowname',v,check=False))]
  if dialogs:
   snap(dialogs[-1],'SDM-reference-Add-URL-Linux'); xd('windowfocus',dialogs[-1],check=False); xd('key','Escape'); time.sleep(.4)
  else: raise RuntimeError('inline Enter did not open the Add URL dialog')
  xd('windowfocus',wid,check=False)
  xd('mousemove','--window',wid,1080,377,'click',1);time.sleep(.5)
  xd('mousemove','--window',wid,1080,442,'click',1);time.sleep(.5)
  snap(wid,'SDM-reference-Selected-Linux')
  xd('mousemove','--window',wid,405,149,'click',1);time.sleep(1.4)
  state=json.loads(cli('status')); assert [i['status'] for i in state['downloads'] if i['id'] in (3,4)]==['Stopped','Stopped'],state
  print('PASS row checkbox multi-selection and toolbar stop',flush=True)
  xd('mousemove','--window',wid,405,149)
  xd('mousemove','--window',wid,275,149,'click',1);time.sleep(1.5)
  state=json.loads(cli('status')); assert [i['status'] for i in state['downloads'] if i['id'] in (3,4)]==['Downloading','Downloading'],state
  print('PASS toolbar resume',flush=True)
  print('PAUSE CLEANUP',cli('pause',3,4),flush=True)
  time.sleep(.6)
  for v in query('.*'):
   if 'active-' in xd('getwindowname',v,check=False): xd('windowunmap',v,check=False)
  xd('windowfocus',wid,check=False)
  xd('mousemove','--window',wid,768,150,'click',1);time.sleep(.6)
  if query('.*'):
   xd('key','Escape');time.sleep(.5)
  xd('windowsize',wid,760,480);xd('mousemove','--window',wid,20,15);time.sleep(.9);snap(wid,'SDM-reference-Compact-Linux')
 finally:
  if app is not None and app.poll() is None:
   sp.run([BIN,'/exit'],env=env,stdout=log,stderr=log,timeout=6)
   try:app.wait(6)
   except sp.TimeoutExpired:os.killpg(app.pid,signal.SIGTERM);app.wait(5)
  srv.shutdown();x.terminate();x.wait(5)
  print('APP LOG:',(root/'application.log').read_text()[-3800:])
run()
