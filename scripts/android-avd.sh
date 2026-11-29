#!/usr/bin/env bash
# Writes the AVD this project boots by hand: avdmanager's create answers
# "null" for a system image it did not install itself, and the emulator
# reads the AVD's two files as well from under it.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$here/android-env.sh"

AVD="${1:-mygo_phone}"
NAME="$AVD"
ROOT="$HOME/.android/avd"
DIR="$ROOT/$NAME.avd"
SYS="$ANDROID_HOME/system-images/android-36/google_apis/$ANDROID_ABI"

if [ ! -d "$SYS" ]; then
	echo "no system image at $SYS" >&2
	exit 1
fi

mkdir -p "$DIR" "$ROOT"

cat >"$ROOT/$NAME.ini" <<EOF
avd.ini.encoding=UTF-8
path=$DIR
path.rel=avd/$NAME.avd
target=android-36
EOF

cat >"$DIR/config.ini" <<EOF
AvdId=$NAME
avd.ini.displayname=$NAME
avd.ini.encoding=UTF-8
abi.type=$ANDROID_ABI
hw.cpu.arch=arm64
hw.cpu.ncore=4
hw.device.name=pixel_7
hw.device.manufacturer=Google
hw.ramSize=3072
vm.heapSize=384
disk.dataPartition.size=6442450944
hw.lcd.width=1080
hw.lcd.height=2340
hw.lcd.density=420
hw.initialOrientation=portrait
hw.gpu.enabled=yes
hw.gpu.mode=auto
hw.keyboard=yes
hw.mainKeys=no
hw.dPad=no
hw.trackBall=no
hw.audioInput=yes
hw.battery=yes
hw.gps=yes
hw.sensors.light=yes
hw.sensors.proximity=yes
hw.accelerometer=yes
hw.camera.back=virtualscene
hw.camera.front=emulated
hw.sdCard=no
image.sysdir.1=system-images/android-36/google_apis/$ANDROID_ABI/
tag.id=google_apis
tag.display=Google APIs
PlayStore.enabled=false
fastboot.forceColdBoot=yes
runtime.network.latency=none
runtime.network.speed=full
EOF

# Android 14+ wants the image's own properties beside the AVD, which
# avdmanager writes from the package: without them the emulator asks.
printf 'AndroidVersion.ApiLevel=36\nSystemImage.Abi=%s\nSystemImage.TagId=google_apis\nSystemImage.TagDisplay=Google APIs\n' "$ANDROID_ABI" >"$DIR/advancedFeatures.ini.tmp" 2>/dev/null || true
rm -f "$DIR/advancedFeatures.ini.tmp"

echo "wrote $DIR"
emulator -list-avds
