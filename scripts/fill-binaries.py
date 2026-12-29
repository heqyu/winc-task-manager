"""Fill main.binaries in plugin.json from the built release archives."""

import hashlib
import json
import os
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
MANIFEST = ROOT / "plugins" / "task-manager" / "plugin.json"
DIST = ROOT / "dist"
REPO = os.environ.get("GITHUB_REPOSITORY", "heqyu/winc-task-manager")
TAG = os.environ.get("GITHUB_REF_NAME", "v1.0.0")


def main():
    manifest = json.loads(MANIFEST.read_text(encoding="utf-8"))
    binaries = {}
    for archive in sorted(DIST.glob("winc-task-manager-*.zip")):
        parts = archive.stem.split("-")
        platform, arch = parts[-2], parts[-1]
        platform = {"darwin": "macos"}.get(platform, platform)
        arch = {"amd64": "x64"}.get(arch, arch)
        key = f"{platform}-{arch}"
        data = archive.read_bytes()
        binaries[key] = {
            "url": f"https://github.com/{REPO}/releases/download/{TAG}/{archive.name}",
            "sha256": hashlib.sha256(data).hexdigest(),
            "size": len(data),
        }
    platforms = manifest["main"]["platforms"]
    expected = {f"{p}-{a}" for p in platforms for a in ("arm64", "x64")}
    missing = sorted(expected - binaries.keys())
    if missing:
        raise SystemExit(f"Missing binaries: {missing}")
    manifest["main"]["binaries"] = {k: binaries[k] for k in sorted(binaries)}
    MANIFEST.write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
