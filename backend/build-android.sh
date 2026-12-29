#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")"
ndk="${ANDROID_NDK_HOME:-${ANDROID_HOME:-$HOME/Android/Sdk}/ndk/28.2.13676358}"
toolchain="$ndk/toolchains/llvm/prebuilt/linux-x86_64/bin"
build_host() {
    dest="../app/src/main/jniLibs/$1/libnovaroom.so"
    mkdir -p "$(dirname "$dest")"
    GOOS=android GOARCH="$2" CGO_ENABLED=1 CC="$toolchain/${3}26-clang" go build -buildvcs=false -buildmode=c-shared -trimpath -ldflags="-s -w -extldflags=-Wl,-z,max-page-size=16384" -o "$dest" .
    rm -f "${dest%.so}.h"
}
build_host x86_64 amd64 x86_64-linux-android
build_host arm64-v8a arm64 aarch64-linux-android
build_host armeabi-v7a arm armv7a-linux-androideabi
