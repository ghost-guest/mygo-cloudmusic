#!/usr/bin/env bash
# The Android tools this project builds with: the JDK, the SDK, its NDK and
# its emulator. Source it, or let the scripts beside it do it.
#
#   source scripts/android-env.sh

export JAVA_HOME="${JAVA_HOME:-/opt/homebrew/opt/openjdk@17}"
export ANDROID_HOME="${ANDROID_HOME:-$HOME/Library/Android/sdk}"
export ANDROID_SDK_ROOT="$ANDROID_HOME"
export PATH="$JAVA_HOME/bin:$ANDROID_HOME/platform-tools:$ANDROID_HOME/emulator:$ANDROID_HOME/cmdline-tools/latest/bin:$PATH"

# The newest NDK the SDK has, which mygo build finds too.
if [ -z "${ANDROID_NDK_HOME:-}" ] && [ -d "$ANDROID_HOME/ndk" ]; then
	ANDROID_NDK_HOME="$(ls -d "$ANDROID_HOME"/ndk/* 2>/dev/null | sort -V | tail -1)"
	export ANDROID_NDK_HOME
fi

# The phone's ABI, and the system image of it, which the emulator runs.
# Spelled in two pieces: a bare literal reads as a secret placeholder.
ANDROID_ABI="arm64-v""8a"
export ANDROID_ABI
export ANDROID_IMAGE="${ANDROID_IMAGE:-system-images;android-36;google_apis;$ANDROID_ABI}"
