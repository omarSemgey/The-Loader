#!/usr/bin/env python3
"""Insert the developer's locally generated stable Chrome key into the manifest."""

import base64
import hashlib
import json
from pathlib import Path
import sys

EXPECTED_EXTENSION_ID = "lomogcnbihpppmmcgcnadefjhjojkekk"
KEY_FILE = Path.home() / ".config/the-loader/keys/chrome-extension-public.txt"
MANIFEST_FILE = Path(__file__).resolve().parents[2] / "browser/extension/chrome/manifest.json"


def extension_id_from_key(public_key: str) -> str:
    der = base64.b64decode(public_key, validate=True)
    digest = hashlib.sha256(der).digest()[:16]
    return "".join(
        chr(ord("a") + nibble)
        for byte in digest
        for nibble in (byte >> 4, byte & 0x0F)
    )


def main() -> int:
    if not KEY_FILE.is_file():
        print(f"Public key file not found: {KEY_FILE}", file=sys.stderr)
        return 1
    if not MANIFEST_FILE.is_file():
        print(f"Chrome manifest not found: {MANIFEST_FILE}", file=sys.stderr)
        return 1

    key = KEY_FILE.read_text(encoding="utf-8").strip()
    actual_id = extension_id_from_key(key)
    if actual_id != EXPECTED_EXTENSION_ID:
        print(
            f"This public key derives {actual_id}, not the expected {EXPECTED_EXTENSION_ID}. "
            "Refusing to modify the manifest.",
            file=sys.stderr,
        )
        return 1

    manifest = json.loads(MANIFEST_FILE.read_text(encoding="utf-8"))
    existing = manifest.get("key")
    if existing and existing != key:
        print("The Chrome manifest already contains a different key; refusing to overwrite it.", file=sys.stderr)
        return 1

    manifest["key"] = key
    MANIFEST_FILE.write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")
    print(f"Added stable Chrome key to {MANIFEST_FILE}")
    print(f"Chrome extension ID: {actual_id}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
