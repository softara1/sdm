#!/usr/bin/env bash
# Linux package tests on a clean runner: install, files, a real download through sdm-cli,
# the window under a virtual display (screenshots), the AppImage and the tar.gz, the .rpm on Fedora.
set +e
mkdir -p capture; R=capture/report.txt; : > $R
ok(){ echo "PASS $1 $2" | tee -a $R; }
bad(){ echo "FAIL $1 $2" | tee -a $R; }
chk(){ if eval "$2"; then ok "$1" ""; else bad "$1" "($2)"; fi; }
ls -l dist | tee -a $R
sudo apt-get update -qq
sudo apt-get install -y -qq xvfb x11-utils imagemagick xdotool openbox mesa-utils libgl1-mesa-dri fonts-dejavu fonts-noto-core libfuse2t64 >/dev/null 2>&1
DEB=$(ls dist/SDM-*-linux-x86_64.deb | head -1)
chk "deb exists" "[ -f '$DEB' ]"
sudo apt-get install -y ./"$DEB" 2>&1 | tail -3
chk "deb installed (dpkg)" "dpkg -s sdm >/dev/null 2>&1"
chk "/usr/bin/sdm" "[ -x /usr/bin/sdm ]"
chk "/usr/bin/sdm-cli" "[ -x /usr/bin/sdm-cli ]"
chk "desktop entry" "grep -q 'Name=Sudan Download Manager' /usr/share/applications/sdm.desktop"
chk "desktop entry Arabic name" "grep -q 'Name\[ar\]' /usr/share/applications/sdm.desktop"
chk "magnet handler declared" "grep -q 'x-scheme-handler/magnet' /usr/share/applications/sdm.desktop"
chk "icon" "[ -f /usr/share/icons/hicolor/256x256/apps/sdm.png ]"
chk "firefox extension shipped" "[ -f /usr/share/sdm/sdm-firefox.xpi ]"
chk "chromium extension shipped" "[ -f /usr/share/sdm/extension-chromium/manifest.json ]"
chk "browser host manifests" "ls /etc/opt/chrome/native-messaging-hosts/*.json /usr/lib/mozilla/native-messaging-hosts/*.json >/dev/null 2>&1"
echo "--- old name leftovers (should be none):" | tee -a $R
dpkg -L sdm | grep -i mister | tee -a $R
chk "no old name in file list" "! dpkg -L sdm | grep -qi mister"
sdm-cli --help 2>&1 | head -5 | tee -a $R
# real download through the engine
mkdir -p /tmp/srv /tmp/dl; head -c 5242880 /dev/urandom > /tmp/srv/test.bin
(cd /tmp/srv && python3 -m http.server 8099 >/dev/null 2>&1 &)
sleep 2
sdm-cli get http://127.0.0.1:8099/test.bin -o /tmp/dl 2>&1 | tail -5 | tee -a $R
chk "sdm-cli downloaded the file, same bytes" "cmp /tmp/srv/test.bin /tmp/dl/test.bin"
# the window
export LIBGL_ALWAYS_SOFTWARE=1 SDM_DATA_DIR=/tmp/sdmdata
shot(){ import -window root capture/$1.png 2>>$R; }
run_gui(){ # $1 = name, $2.. = command
  name=$1; shift
  xvfb-run -a -s "-screen 0 1280x800x24" bash -c "
    openbox >/dev/null 2>&1 &
    sleep 2
    $* > capture/$name.log 2>&1 &
    pid=\$!
    sleep 15
    if kill -0 \$pid 2>/dev/null; then echo ALIVE > capture/$name.alive; else echo DEAD > capture/$name.alive; fi
    xdotool search --onlyvisible --name '' getwindowname %@ 2>/dev/null | head -10 > capture/$name.windows
    import -window root capture/$name-1.png
    # a second look after a click on the middle of the screen (dialogs that wait for a key)
    xdotool key Escape; sleep 2
    import -window root capture/$name-2.png
    kill \$pid 2>/dev/null; sleep 2
  "
}
rm -rf /tmp/sdmdata; run_gui deb-en /usr/bin/sdm
chk "deb app window stays up 15 s" "grep -q ALIVE capture/deb-en.alive"
cat capture/deb-en.windows | tee -a $R
ls /tmp/sdmdata 2>/dev/null | tee -a $R
# Arabic: set the language in the list file the first run made
python3 - <<'PY'
import json,os
p='/tmp/sdmdata/downloads.json'
if os.path.exists(p):
    j=json.load(open(p)); j.setdefault('settings',{}); j['settings']['language']='ar'; j['settings']['language_asked']=True
    json.dump(j,open(p,'w')); print('language set to ar')
else: print('no downloads.json')
PY
run_gui deb-ar /usr/bin/sdm
chk "Arabic start stays up" "grep -q ALIVE capture/deb-ar.alive"
# AppImage
AI=$(ls dist/SDM-*-linux-x86_64.AppImage | head -1); chmod +x "$AI"
chk "AppImage exists" "[ -f '$AI' ]"
rm -rf /tmp/sdmdata2; export SDM_DATA_DIR=/tmp/sdmdata2
run_gui appimage "APPIMAGE_EXTRACT_AND_RUN=1 $PWD/$AI"
chk "AppImage window stays up 15 s" "grep -q ALIVE capture/appimage.alive"
# tar.gz
mkdir -p /tmp/tgz && tar -C /tmp/tgz -xzf dist/SDM-*-linux-x86_64.tar.gz
T=$(ls -d /tmp/tgz/SDM-*)
chk "tar.gz holds the programs" "[ -x $T/sdm ] && [ -x $T/sdm-cli ] && [ -f $T/LICENSE ]"
rm -f /tmp/dl/test.bin; $T/sdm-cli get http://127.0.0.1:8099/test.bin -o /tmp/dl 2>&1 | tail -2 | tee -a $R
chk "tar.gz sdm-cli downloaded the file" "cmp /tmp/srv/test.bin /tmp/dl/test.bin"
# uninstall
sudo apt-get remove -y sdm >/dev/null 2>&1
chk "deb uninstalls clean" "[ ! -e /usr/bin/sdm ] && [ ! -e /usr/share/applications/sdm.desktop ]"
# rpm on Fedora
RPM=$(ls dist/SDM-*-linux-x86_64.rpm | head -1)
docker run --rm -v "$PWD/dist:/d" fedora:latest bash -c "dnf install -y /d/$(basename $RPM) >/tmp/dnf.log 2>&1; tail -3 /tmp/dnf.log; ls -l /usr/bin/sdm /usr/bin/sdm-cli /usr/share/applications/sdm.desktop; sdm-cli --help | head -3" 2>&1 | tee -a $R | tail -12
docker run --rm -v "$PWD/dist:/d" fedora:latest bash -c "dnf install -y /d/$(basename $RPM) >/dev/null 2>&1; [ -x /usr/bin/sdm ] && [ -f /usr/share/applications/sdm.desktop ]" && ok "rpm installs on Fedora" "" || bad "rpm installs on Fedora" ""
cat $R | grep -c PASS; grep FAIL $R
exit 0
