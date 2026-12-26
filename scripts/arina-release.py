#!/usr/bin/env python3
"""Sign ArinaDesk releases. Keep arina-update.key offline and backed up.

  arina-release.py keygen
  arina-release.py sign ArinaDesk.exe 1.5.3+1 https://desk.arinet.ir [notes.txt]
"""
import base64, datetime, hashlib, json, os, re, sys
from pathlib import Path

from cryptography.hazmat.primitives import serialization as s
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey

KEY = Path("arina-update.key")
CONTEXT = b"RustDesk update metadata v1\n"


def keygen():
    if KEY.exists():
        sys.exit(f"{KEY} already exists")
    key = Ed25519PrivateKey.generate()
    raw = key.private_bytes(s.Encoding.Raw, s.PrivateFormat.Raw, s.NoEncryption())
    fd = os.open(KEY, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    os.write(fd, base64.b64encode(raw))
    os.close(fd)
    public = key.public_key().public_bytes(s.Encoding.Raw, s.PublicFormat.Raw)
    print("public key for rdgen:", base64.b64encode(public).decode())


def sign(exe, version, base, notes_file=None):
    if not re.fullmatch(r"\d+\.\d+\.\d+(\+\d+)?", version):
        sys.exit("version must look like 1.5.3+1")
    name = Path(exe).name
    if not re.fullmatch(r"[A-Za-z0-9._-]+\.exe", name):
        sys.exit("file name: latin letters, digits, . _ - only")
    data = Path(exe).read_bytes()
    release = "v" + version
    notes = Path(notes_file).read_text(encoding="utf-8").strip() if notes_file else ""
    meta = json.dumps({
        "schema_version": 1, "app": "rustdesk", "package_id": "rustdesk",
        "version": version, "release_id": release,
        "published_at": datetime.datetime.now(datetime.timezone.utc).isoformat(),
        "signature_key_id": "custom-update",
        "notes": notes,
        "artifacts": [{
            "platform": "windows", "arch": "x86_64", "format": "exe",
            "url": f"{base.rstrip('/')}/rustdesk/rustdesk/releases/download/{release}/{name}",
            "file_name": name, "size": len(data),
            "sha256": hashlib.sha256(data).hexdigest(),
        }],
    }).encode()
    key = Ed25519PrivateKey.from_private_bytes(base64.b64decode(KEY.read_text()))
    Path("rustdesk-update.json").write_bytes(meta)
    Path("rustdesk-update.json.sig").write_text(json.dumps({
        "schema_version": 1, "algorithm": "ed25519", "key_id": "custom-update",
        "signature": base64.b64encode(key.sign(CONTEXT + meta)).decode(),
    }))
    print("wrote rustdesk-update.json and rustdesk-update.json.sig")


if __name__ == "__main__":
    if sys.argv[1:] == ["keygen"]:
        keygen()
    elif len(sys.argv) in (5, 6) and sys.argv[1] == "sign":
        sign(*sys.argv[2:])
    else:
        sys.exit(__doc__)
