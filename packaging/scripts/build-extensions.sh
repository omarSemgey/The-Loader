#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd -- "$SCRIPT_DIR/../.." && pwd)"
OUTPUT_DIR="${GITHUB_WORKSPACE:-$ROOT_DIR}"

command -v python3 >/dev/null || {
    echo "Error: python3 is required"
    exit 1
}

command -v zip >/dev/null || {
    echo "Error: zip is required"
    exit 1
}

cd "$ROOT_DIR"

python3 - <<'PY'
import base64
import hashlib
import json
from pathlib import Path

expected_id = "lomogcnbihpppmmcgcnadefjhjojkekk"

manifest_path = Path("browser/extension/chrome/manifest.json")
manifest = json.loads(manifest_path.read_text())
key = manifest.get("key")

if not key:
    raise SystemExit("Chrome manifest is missing its permanent public key")

der = base64.b64decode(key, validate=True)
digest = hashlib.sha256(der).digest()[:16]

actual_id = "".join(
    chr(ord("a") + nibble)
    for byte in digest
    for nibble in (byte >> 4, byte & 15)
)

if actual_id != expected_id:
    raise SystemExit(
        f"Chrome key derives ID {actual_id}, expected {expected_id}"
    )

firefox_dir = Path("browser/extension/firefox")
firefox_manifest_path = firefox_dir / "manifest.json"

if not firefox_manifest_path.is_file():
    raise SystemExit("Missing Firefox extension manifest")

firefox_manifest = json.loads(firefox_manifest_path.read_text())

if not firefox_manifest.get("version"):
    raise SystemExit("Firefox manifest is missing its version")

if not (firefox_dir / "background.js").is_file():
    raise SystemExit("Missing Firefox background.js")

if not (Path("browser/extension/chrome") / "background.js").is_file():
    raise SystemExit("Missing Chrome background.js")

print(f"Validated Chrome extension ID: {expected_id}")
print(f"Validated Firefox extension version: {firefox_manifest['version']}")
PY

mkdir -p "$OUTPUT_DIR"

rm -f \
    "$OUTPUT_DIR/the-loader-firefox.xpi" \
    "$OUTPUT_DIR/the-loader-chrome.zip"

(
    cd browser/extension/firefox
    zip -q "$OUTPUT_DIR/the-loader-firefox.xpi" manifest.json background.js
)

(
    cd browser/extension/chrome
    zip -qr "$OUTPUT_DIR/the-loader-chrome.zip" .
)

echo "Browser extensions packaged successfully"