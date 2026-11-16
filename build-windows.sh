#!/bin/sh
# Build Munazzil for Windows (64-bit).
#
# -H windowsgui is REQUIRED, not optional: without it the exe is built as a
# CONSOLE program and Windows opens a black terminal window with the app.
# This exact defect shipped once and was confirmed broken by the user, so
# this script refuses to produce an exe whose PE subsystem byte is not 2
# (WINDOWS_GUI). Never bypass the check.
set -e
cd "$(dirname "$0")"
mkdir -p dist

CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath \
	-ldflags="-s -w -H windowsgui" -o dist/munazzil.exe .

# Mandatory post-build gate: PE subsystem must be 2 (WINDOWS_GUI).
# PE header offset lives at 0x3C; subsystem word at PE+0x5C.
pe=$(od -An -tu4 -j 60 -N4 dist/munazzil.exe | tr -d ' ')
sub=$(od -An -tu2 -j $((pe + 92)) -N2 dist/munazzil.exe | tr -d ' ')
if [ "$sub" != "2" ]; then
	echo "FATAL: dist/munazzil.exe PE subsystem=$sub, want 2 (WINDOWS_GUI)." >&2
	echo "The exe would open with a black console window. Refusing to ship." >&2
	exit 1
fi
echo "OK: dist/munazzil.exe subsystem=WINDOWS_GUI"
sha256sum dist/munazzil.exe
