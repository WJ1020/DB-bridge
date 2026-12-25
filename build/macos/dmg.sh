#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
ditto 'dist/DB Bridge.app' "$stage/DB Bridge.app"
ln -s /Applications "$stage/Applications"
cp README.md LICENSE THIRD_PARTY_NOTICES.txt "$stage/"
mkdir "$stage/docs"
cp docs/*.md docs/how-it-works.svg "$stage/docs/"
hdiutil create -quiet -ov -volname 'DB Bridge' -srcfolder "$stage" -format UDZO -fs HFS+ dist/DB-Bridge-macOS-universal.dmg
hdiutil verify -quiet dist/DB-Bridge-macOS-universal.dmg
