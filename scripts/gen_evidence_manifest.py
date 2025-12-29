#!/usr/bin/env python3
import hashlib, json, sys
from pathlib import Path

def sha256_path(p: Path) -> str:
    return hashlib.sha256(p.read_bytes()).hexdigest()

def main():
    if len(sys.argv) < 4:
        print("Usage: scripts/gen_evidence_manifest.py <sot_path> <out_manifest.json> <path1> [path2 ...]")
        return 2

    sot_path = Path(sys.argv[1])
    out_path = Path(sys.argv[2])
    paths = [Path(p) for p in sys.argv[3:]]

    if not sot_path.exists():
        print(f"ERROR: missing SoT: {sot_path}")
        return 2

    files = []
    for p in paths:
        if not p.exists():
            print(f"ERROR: missing file: {p}")
            return 2
        if p.is_dir():
            for f in sorted([x for x in p.rglob("*") if x.is_file()], key=lambda x: str(x)):
                files.append({"path": str(f), "sha256": sha256_path(f)})
        else:
            files.append({"path": str(p), "sha256": sha256_path(p)})

    files = sorted(files, key=lambda x: x["path"])

    manifest = {
        "source": {"path": str(sot_path), "sha256": sha256_path(sot_path)},
        "files": files,
    }

    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_text(json.dumps(manifest, ensure_ascii=False, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    print(f"OK: wrote {out_path} (files={len(files)})")
    return 0

if __name__ == "__main__":
    raise SystemExit(main())
