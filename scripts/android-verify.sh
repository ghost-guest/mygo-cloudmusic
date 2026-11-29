#!/usr/bin/env bash
# Installs the Android build on the emulator, opens it, and keeps what it
# drew and what it said: a screenshot, and its log, for a look and for a
# crash.
#
#   scripts/android-verify.sh [OUT_DIR]
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$here/android-env.sh"

PKG="${PKG:-dev.egoist.cloudmusic}"
OUT="${1:-/tmp/mygo-android-verify}"
mkdir -p "$OUT"

apk=$(ls -t "$here/../build/android/"*.apk 2>/dev/null | head -1)
if [ -z "$apk" ]; then
	echo "no apk in build/android: run go tool mygo build -platform android" >&2
	exit 1
fi
echo "apk $apk"

"$here/android-emulator.sh" start >/dev/null
adb install -r -g "$apk" | tail -1
adb logcat -c
adb shell am force-stop "$PKG"
adb shell am start -n "$PKG"/dev.mygo.MyGoActivity >/dev/null
sleep 8
adb exec-out screencap -p >"$OUT/1-home.png"
echo "$OUT/1-home.png"

if adb logcat -d 2>/dev/null | grep -qiE "FATAL EXCEPTION|panic:|ANR in $PKG"; then
	echo "--- crash ---"
	adb logcat -d | grep -A 30 -iE "FATAL EXCEPTION|panic:|ANR in $PKG" | head -60
	exit 1
fi
echo "no crash in the first seconds"
