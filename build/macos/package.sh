#!/usr/bin/env bash
# Requires macOS with Command Line Tools. Run after building frontend/dist.
set -euo pipefail
cd "$(dirname "$0")/../.."
output="${APP_OUT:-dist/DB Bridge.app}"
mkdir -p .build/appicon.iconset "$output/Contents/MacOS" "$output/Contents/Resources"
cp build/macos/Info.plist "$output/Contents/Info.plist"
for locale in en zh-Hans zh-Hant; do
    mkdir -p "$output/Contents/Resources/$locale.lproj"
    cp "build/macos/$locale.lproj/InfoPlist.strings" "$output/Contents/Resources/$locale.lproj/"
done
if [[ build/appicon.png -nt "$output/Contents/Resources/appicon.icns" ]]; then
    for size in 16 32 128 256 512; do
        sips -z "$size" "$size" build/appicon.png --out ".build/appicon.iconset/icon_${size}x${size}.png" >/dev/null
        double=$((size*2))
        sips -z "$double" "$double" build/appicon.png --out ".build/appicon.iconset/icon_${size}x${size}@2x.png" >/dev/null
    done
    iconutil -c icns .build/appicon.iconset -o "$output/Contents/Resources/appicon.icns"
fi
export MACOSX_DEPLOYMENT_TARGET=12.3
# Keep cgo's cache key in sync with the deployment target, even if a local
# desktop test has already built this package against a newer system SDK.
export CGO_CFLAGS="${CGO_CFLAGS:--O2 -g} -mmacosx-version-min=$MACOSX_DEPLOYMENT_TARGET"
for arch in arm64 amd64; do
    echo "Building macOS $arch"
    CGO_ENABLED=1 GOOS=darwin GOARCH=$arch go build -tags desktop,production -trimpath -buildvcs=false -ldflags="-s -w" -o ".build/db-bridge-$arch" .
done
lipo -create .build/db-bridge-{arm64,amd64} -output .build/db-bridge-universal
mv .build/db-bridge-universal "$output/Contents/MacOS/db-bridge"
cp LICENSE THIRD_PARTY_NOTICES.txt "$output/Contents/Resources/"
codesign --force --sign "${MAC_SIGN_IDENTITY:--}" "$output"
codesign --verify --strict "$output"
lipo -archs "$output/Contents/MacOS/db-bridge"
if [[ -z "${APP_OUT:-}" ]]; then
    ditto -c -k --keepParent "$output" dist/DB-Bridge-macOS-universal.zip
fi
