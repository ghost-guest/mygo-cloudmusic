#!/usr/bin/env bash
# Builds the APKs a GitHub Release carries: one for phones (arm64 only, the
# smallest) and one universal for anything else. Both are signed with the
# release key named in mygo.json, whose passwords come from the environment
# or from ~/.config/mygo-cloudmusic/signing.txt.
#
#   scripts/android-release.sh
#
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/android-env.sh

signing="${MYGO_SIGNING_FILE:-$HOME/.config/mygo-cloudmusic/signing.txt}"
if [ -z "${MYGO_ANDROID_KEYSTORE_PASSWORD:-}" ] && [ -f "$signing" ]; then
	set -a
	# shellcheck disable=SC1090
	. "$signing"
	set +a
	MYGO_ANDROID_KEYSTORE_PASSWORD="${MYGO_ANDROID_KEYSTORE_PASSWORD:-$storepass}"
	MYGO_ANDROID_KEY_PASSWORD="${MYGO_ANDROID_KEY_PASSWORD:-$keypass}"
	export MYGO_ANDROID_KEYSTORE_PASSWORD MYGO_ANDROID_KEY_PASSWORD
fi
if [ -z "${MYGO_ANDROID_KEYSTORE_PASSWORD:-}" ]; then
	echo "no keystore password: export MYGO_ANDROID_KEYSTORE_PASSWORD, or write $signing" >&2
	exit 1
fi

version=$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' mygo.json | head -1)
name=mygo-cloudmusic-$version
out=build/release
rm -rf "$out"
mkdir -p "$out"

build() { # platform suffix
	local log
	log=$(mktemp)
	if ! go tool mygo build -platform "$1" >"$log" 2>&1; then
		tail -20 "$log" >&2
		rm -f "$log"
		return 1
	fi
	rm -f "$log"
	cp "build/android/$name.apk" "$out/$name-$2.apk"
	echo "  $out/$name-$2.apk"
}

echo "building $name for phones"
build android/arm64 arm64
echo "building $name for every ABI"
build android universal

bt="$ANDROID_HOME/build-tools/36.0.0"
if [ -x "$bt/apksigner" ] && [ -n "${JAVA_HOME:-}" ]; then
	for apk in "$out"/*.apk; do
		printf '%s: ' "$(basename "$apk")"
		"$bt/apksigner" verify --print-certs "$apk" 2>/dev/null |
			sed -n 's/^Signer #1 certificate DN: /signed by /p'
	done
fi
du -h "$out"/*.apk | sed 's/^/  /'
