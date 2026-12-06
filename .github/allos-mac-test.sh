#!/usr/bin/env bash
# macOS dmg tests on a runner: mount, install to /Applications, signature, a real download
# through sdm-cli, start the app and screenshot it.
set +e
arch=$1
mkdir -p capture; R=capture/report-$arch.txt; : > $R
ok(){ echo "PASS $1 $2" | tee -a $R; }
bad(){ echo "FAIL $1 $2" | tee -a $R; }
chk(){ if eval "$2"; then ok "$1" ""; else bad "$1" "($2)"; fi; }
uname -m | tee -a $R; sw_vers | tee -a $R
ls -l dist | tee -a $R
DMG=$(ls dist/SDM-*-macos-$arch-*.dmg | head -1)
chk "dmg exists" "[ -f '$DMG' ]"
hdiutil attach "$DMG" -nobrowse -mountpoint /Volumes/SDMTEST 2>&1 | tail -2 | tee -a $R
chk "app inside the dmg" "[ -d /Volumes/SDMTEST/SDM.app ]"
chk "Applications link inside the dmg" "[ -L /Volumes/SDMTEST/Applications ]"
cp -R /Volumes/SDMTEST/SDM.app /Applications/
hdiutil detach /Volumes/SDMTEST >/dev/null 2>&1
A=/Applications/SDM.app
chk "app copied to /Applications" "[ -x $A/Contents/MacOS/sdm ]"
plutil -p $A/Contents/Info.plist | tee -a $R
chk "display name is Sudan Download Manager" "plutil -p $A/Contents/Info.plist | grep -q 'Sudan Download Manager'"
chk "no old name in the bundle" "! grep -rIl -i misterdownloadmanager $A/Contents/Info.plist"
codesign -dv $A 2>&1 | tee -a $R
chk "signature verifies" "codesign --verify --strict --deep $A"
file $A/Contents/MacOS/sdm | tee -a $R
chk "binary is $arch" "file $A/Contents/MacOS/sdm | grep -q $( [ $arch = arm64 ] && echo arm64 || echo x86_64 )"
spctl --assess --type execute -vv $A 2>&1 | tee -a $R   # expected: rejected (not notarized)
chk "extension files in the bundle" "[ -f $A/Contents/Resources/sdm-firefox.xpi ] && [ -f $A/Contents/Resources/extension-chromium/manifest.json ]"
mkdir -p /tmp/srv /tmp/dl; head -c 5242880 /dev/urandom > /tmp/srv/test.bin
(cd /tmp/srv && python3 -m http.server 8099 >/dev/null 2>&1 &)
sleep 2
$A/Contents/MacOS/sdm-cli get http://127.0.0.1:8099/test.bin -o /tmp/dl 2>&1 | tail -4 | tee -a $R
chk "sdm-cli downloaded the file, same bytes" "cmp /tmp/srv/test.bin /tmp/dl/test.bin"
export SDM_DATA_DIR=/tmp/sdmdata; rm -rf $SDM_DATA_DIR
$A/Contents/MacOS/sdm > capture/app.log 2>&1 &
pid=$!
sleep 15
if kill -0 $pid 2>/dev/null; then ok "app stays up 15 s" ""; else bad "app stays up 15 s" "(exited)"; fi
screencapture -x capture/app-1.png 2>>$R; ls -l capture/app-1.png | tee -a $R
osascript -e 'tell application "System Events" to get name of every window of (processes where background only is false)' 2>&1 | tee -a $R | head -3
sleep 2; screencapture -x capture/app-2.png 2>>$R
kill $pid 2>/dev/null
tail -20 capture/app.log | tee -a $R
grep -c PASS $R; grep FAIL $R
exit 0
