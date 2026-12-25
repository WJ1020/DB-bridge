#!/bin/sh
# Run on Debian 12 / Ubuntu 24.04 (or a compatible Linux builder) after
# npm ci && npm run build in frontend/. Build prerequisites: Go 1.26,
# gcc, libc6-dev, pkg-config, libgtk-3-dev, libwebkit2gtk-4.1-dev, dpkg.
set -eu
cd "$(dirname "$0")/../.."
[ "$(go env GOOS)" = linux ] || { echo 'Build this package on Linux.' >&2; exit 1; }
arch="$(go env GOARCH)"
case "$arch" in
  amd64|arm64) ;;
  *) echo "Unsupported architecture: $arch" >&2; exit 1 ;;
esac
version="$(sed -n 's/^const version = "\([0-9.]*\)"/\1/p' main.go)"
[ -n "$version" ] && [ -s frontend/dist/index.html ] || {
  echo 'Check main.go version and build frontend/dist first.' >&2
  exit 1
}
out="${DBBRIDGE_OUT:-dist/linux-$arch}"
mkdir -p "$out"
staging="$(mktemp -d)"
trap 'rm -rf "$staging"' EXIT
export CGO_ENABLED=1
go build -mod=readonly -tags 'desktop,production,webkit2_41' -trimpath -ldflags '-s -w' -o "$out/db-bridge" .
install -Dm755 "$out/db-bridge" "$staging/usr/bin/db-bridge"
install -Dm644 build/linux/db-bridge.desktop "$staging/usr/share/applications/db-bridge.desktop"
install -Dm644 frontend/logo.svg "$staging/usr/share/icons/hicolor/scalable/apps/db-bridge.svg"
install -Dm644 LICENSE "$staging/usr/share/doc/db-bridge/copyright"
install -Dm644 THIRD_PARTY_NOTICES.txt "$staging/usr/share/doc/db-bridge/THIRD_PARTY_NOTICES.txt"
chmod 0755 "$staging"
mkdir -m755 "$staging/DEBIAN"
cat > "$staging/DEBIAN/control" <<CONTROL
Package: db-bridge
Version: $version
Architecture: $arch
Maintainer: DB Bridge contributors
Section: database
Priority: optional
Depends: libc6 (>= 2.36), libgtk-3-0, libwebkit2gtk-4.1-0, libsoup-3.0-0, libglib2.0-0, dbus, default-dbus-session-bus | dbus-session-bus
Recommends: gnome-keyring
Description: DB Bridge desktop connection manager and local MCP server
 Manage MySQL and PostgreSQL access from MCP clients. Credentials are
 stored in a Secret Service keyring in the current desktop session.
CONTROL
deb="$out/db-bridge_${version}_${arch}.deb"
dpkg-deb --root-owner-group -Zxz -z4 --build "$staging" "$deb"
dpkg-deb --contents "$deb"
if [ "$(go env GOHOSTARCH)" = "$arch" ]; then
  "$out/db-bridge" --version
fi
