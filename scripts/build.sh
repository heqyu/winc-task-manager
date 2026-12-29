#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
mkdir -p "$ROOT/dist"
cd "$ROOT/plugins/task-manager"
for target in darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64 windows/arm64; do
  os=${target%/*}
  arch=${target#*/}
  case "$arch" in amd64) goarch=amd64 ;; *) goarch=arm64 ;; esac
  ext=""
  if [ "$os" = "windows" ]; then ext=".exe"; fi
  name="winc-task-manager${ext}"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$goarch" go build -trimpath -ldflags="-s -w" -o "$ROOT/dist/$name" .
  python3 -c 'import sys, zipfile; z = zipfile.ZipFile(sys.argv[1], "w", zipfile.ZIP_DEFLATED); z.write(sys.argv[2], sys.argv[3]); z.close()' \
    "$ROOT/dist/winc-task-manager-$os-$goarch.zip" "$ROOT/dist/$name" "$name"
  rm "$ROOT/dist/$name"
done
python3 "$ROOT/scripts/fill-binaries.py"
