#!/usr/bin/env bash
# Run with Bash or Git Bash and go-winres v0.3.3 on PATH.
set -euo pipefail
cd "$(dirname "$0")/../.."
go-winres simply --icon build/appicon.ico --manifest gui --arch amd64,arm64 --product-name "DB Bridge" --product-version 0.2.0 --file-version 0.2.0 --file-description "DB Bridge desktop and MCP service" --original-filename db-bridge.exe
for arch in amd64 arm64; do
    echo "Building Windows $arch"
    mkdir -p "dist/windows-$arch"
    CGO_ENABLED=0 GOOS=windows GOARCH=$arch go build -tags desktop,production -trimpath -buildvcs=false -ldflags="-s -w -H windowsgui" -o "dist/windows-$arch/db-bridge.exe" .
    python3 - "$arch" <<'PY'
from pathlib import Path
import sys
import zipfile

arch = sys.argv[1]
with zipfile.ZipFile(f"dist/DB-Bridge-Windows-{arch}.zip", "w", zipfile.ZIP_DEFLATED) as archive:
    for item in [f"dist/windows-{arch}/db-bridge.exe", "README.md", "LICENSE", "THIRD_PARTY_NOTICES.txt"]:
        archive.write(item, Path(item).name)
    for doc in [*sorted(Path("docs").glob("*.md")), Path("docs/how-it-works.svg")]:
        archive.write(doc, doc.as_posix())
PY
done
