#!/usr/bin/env bash
# An Android emulator a script, or an agent, drives without a window: boot
# it, install the app, look at what it shows, tap it, read its log. Every
# command prints one line of what it did, and exits non-zero when it failed.
#
#   scripts/android-emulator.sh start           # boot the AVD, wait for it
#   scripts/android-emulator.sh install FILE.apk
#   scripts/android-emulator.sh shot [OUT.png]  # the screen, to OUT or /tmp
#   scripts/android-emulator.sh tap X Y         # a finger at a point
#   scripts/android-emulator.sh swipe X1 Y1 X2 Y2
#   scripts/android-emulator.sh text "七里香"    # type, in the field focused
#   scripts/android-emulator.sh back | home | app
#   scripts/android-emulator.sh logcat [FILTER]
#   scripts/android-emulator.sh ui               # the view tree, as XML
#   scripts/android-emulator.sh stop

set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=android-env.sh
source "$here/android-env.sh"

AVD="${AVD:-mygo_phone}"
IMAGE="${IMAGE:-$ANDROID_IMAGE}"
DEVICE="${DEVICE:-pixel_7}"
SHOT="${SHOT:-/tmp/mygo-android.png}"
PKG="${PKG:-dev.egoist.cloudmusic}"
SERIAL="${SERIAL:-emulator-5554}"

adb_() { adb -s "$SERIAL" "$@"; }

running() {
	adb devices | grep -q "^$SERIAL[[:space:]]*device"
}

booted() {
	[ "$(adb_ shell getprop sys.boot_completed 2>/dev/null | tr -d '\r')" = "1" ]
}

cmd_start() {
	if ! booted; then
		if ! emulator -list-avds | grep -qx "$AVD"; then
			echo "creating $AVD"
			echo no | avdmanager create avd -n "$AVD" -k "$IMAGE" -d "$DEVICE" --force >/dev/null
			# A screen like a phone's, and enough memory for a music app.
			cfg="$HOME/.android/avd/$AVD.avd/config.ini"
			printf 'hw.lcd.density=420\nhw.lcd.width=1080\nhw.lcd.height=2340\nhw.ramSize=3072\nhw.keyboard=yes\n' >>"$cfg"
		fi
		echo "booting $AVD"
		# No window: what it draws is read back with screencap.
		nohup emulator -avd "$AVD" -no-window -no-audio -no-boot-anim -gpu swiftshader_indirect \
			-netdelay none -netspeed full -no-snapshot-save -port 5554 >/tmp/emulator-$AVD.log 2>&1 &
		adb wait-for-device
	fi
	for _ in $(seq 1 120); do
		booted && break
		sleep 2
	done
	booted || { echo "the emulator did not boot: /tmp/emulator-$AVD.log" >&2; exit 1; }
	adb_ shell settings put global window_animation_scale 0 >/dev/null 2>&1 || true
	adb_ shell settings put global transition_animation_scale 0 >/dev/null 2>&1 || true
	adb_ shell settings put global animator_duration_scale 0 >/dev/null 2>&1 || true
	echo "booted $SERIAL"
}

cmd_stop() {
	adb_ emu kill >/dev/null 2>&1 || true
	echo "stopped $SERIAL"
}

cmd_install() {
	local apk="${1:?an .apk to install}"
	adb_ install -r -g "$apk" | tail -1
}

cmd_shot() {
	local out="${1:-$SHOT}"
	adb_ exec-out screencap -p >"$out"
	echo "$out"
}

cmd_tap() {
	adb_ shell input tap "${1:?x}" "${2:?y}"
	echo "tapped $1 $2"
}

cmd_swipe() {
	adb_ shell input swipe "$1" "$2" "$3" "$4" "${5:-300}"
	echo "swiped $1 $2 $3 $4"
}

cmd_text() {
	# input text takes no spaces or Chinese: each character is its own event.
	local s="${1:?text}"
	adb_ shell input text "$(printf '%s' "$s" | sed 's/ /%s/g')"
	echo "typed $s"
}

cmd_key() {
	adb_ shell input keyevent "$1"
	echo "key $1"
}

cmd_logcat() {
	local filter="${1:-}"
	adb_ logcat -d -v brief ${filter:+-s "$filter"} | tail -120
}

cmd_ui() {
	adb_ shell uiautomator dump /sdcard/ui.xml >/dev/null 2>&1
	adb_ shell cat /sdcard/ui.xml
}

cmd_app() {
	adb_ shell monkey -p "$PKG" -c android.intent.category.LAUNCHER 1 >/dev/null 2>&1
	echo "launched $PKG"
}

case "${1:-}" in
start) cmd_start ;;
stop) cmd_stop ;;
install) shift && cmd_install "$@" ;;
shot) shift && cmd_shot "$@" ;;
tap) shift && cmd_tap "$@" ;;
swipe) shift && cmd_swipe "$@" ;;
text) shift && cmd_text "$@" ;;
back) cmd_key 4 ;;
home) cmd_key 3 ;;
app) cmd_app ;;
logcat) shift && cmd_logcat "${1:-}" ;;
ui) cmd_ui ;;
*)
	sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'
	exit 2
	;;
esac
