#!/bin/sh
set -eu
prefix=$(pkg-config --variable=prefix libjpeg)
test "$(pkg-config --modversion libjpeg)" = 3.2.1
base=bin/PrintCrop.app/Contents
licenses="$base/Resources/Licenses"
mkdir -p "$base/MacOS" "$base/lib" "$licenses"
python3 scripts/package.py plist "$base/Info.plist"
plutil -lint "$base/Info.plist"
cp -f scripts/PrintCrop.icns "$base/Resources/PrintCrop.icns"
export MACOSX_DEPLOYMENT_TARGET=13.0
go build -trimpath -tags 'desktop production' -ldflags="-s -w -extldflags=-mmacosx-version-min=13.0" -o "$base/MacOS/PrintCrop" .
cp -f "$prefix/bin/jpegtran" "$base/MacOS/jpegtran"
cp -f -L "$prefix/lib/libjpeg.8.dylib" "$base/lib/libjpeg.8.dylib"
python3 scripts/licenses.py "$licenses" "$prefix/share/doc/libjpeg-turbo"
for path in "$base/MacOS/PrintCrop" "$base/MacOS/jpegtran" "$base/lib/libjpeg.8.dylib"
do
 lipo "$path" -verify_arch arm64
 otool -L "$path"
done
env -i PATH=/usr/bin:/bin "$base/MacOS/jpegtran" -version
