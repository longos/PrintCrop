#!/bin/sh
set -eu
prefix=$(pkg-config --variable=prefix libjpeg)
test "$(pkg-config --modversion libjpeg)" = 3.2.1
base=bin/PrintCrop.app/Contents
licenses="$base/Resources/Licenses"
mkdir -p "$base/MacOS" "$base/lib" "$licenses"
cp -f scripts/Info.plist "$base/Info.plist"
plutil -lint "$base/Info.plist"
cp -f scripts/PrintCrop.icns "$base/Resources/PrintCrop.icns"
export MACOSX_DEPLOYMENT_TARGET=13.0
go build -trimpath -tags 'desktop production' -ldflags="-s -w -extldflags=-mmacosx-version-min=13.0" -o "$base/MacOS/PrintCrop" .
cp -f "$prefix/bin/jpegtran" "$base/MacOS/jpegtran"
cp -f -L "$prefix/lib/libjpeg.8.dylib" "$base/lib/libjpeg.8.dylib"
cp -f "$prefix/share/doc/libjpeg-turbo/LICENSE.md" "$licenses/libjpeg-turbo.md"
cp -f "$prefix/share/doc/libjpeg-turbo/README.ijg" "$licenses/README.ijg"
echo 'This software is based in part on the work of the Independent JPEG Group.' > "$licenses/NOTICE.txt"
golicense="$(go env GOROOT)/LICENSE"
test -f "$golicense" || golicense="$(go env GOROOT)/../LICENSE"
cp -f "$golicense" "$licenses/Go.txt"
cp -f "$(go list -m -f '{{.Dir}}' github.com/wailsapp/wails/v3)/LICENSE" "$licenses/Wails.txt"
cp -f "$(go list -m -f '{{.Dir}}' github.com/adrg/xdg)/LICENSE" "$licenses/xdg.txt"
cp -f frontend/node_modules/svelte/LICENSE.md "$licenses/Svelte.md"
cp -f frontend/node_modules/clsx/license "$licenses/clsx.txt"
cp -f frontend/node_modules/esm-env/LICENSE "$licenses/esm-env.txt"
cp -f frontend/node_modules/devalue/LICENSE "$licenses/devalue.txt"
for path in "$base/MacOS/PrintCrop" "$base/MacOS/jpegtran" "$base/lib/libjpeg.8.dylib"
do
 lipo -verify_arch arm64 "$path"
 otool -L "$path"
done
env -i PATH=/usr/bin:/bin "$base/MacOS/jpegtran" -version
