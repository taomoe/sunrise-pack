#!/usr/bin/env python3
"""Fetch pinned mod sources listed in pack/profile.toml.

Mods without `url` are treated as local sources and left alone.
"""

from __future__ import annotations

import subprocess
import tomllib
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
PROFILE = ROOT / "pack/profile.toml"


def run(cmd: list[str], cwd: Path | None = None) -> None:
    print("$", " ".join(cmd), flush=True)
    subprocess.run(cmd, cwd=cwd, check=True)


def main() -> None:
    profile = tomllib.loads(PROFILE.read_text(encoding="utf-8"))
    entries = profile.get("mods", [])
    if not entries:
        print("no pinned mod entries: mods/ is used as-is")
        return
    for entry in entries:
        url = entry.get("url")
        if not url:
            print(f"{entry['id']}: local source, skipped")
            continue
        dest = (ROOT / entry["source"]).resolve()
        commit = entry.get("commit", "HEAD")
        if not (dest / ".git").exists():
            run(["git", "clone", url, str(dest)])
        run(["git", "fetch", "--depth=1", "origin", commit], cwd=dest)
        run(["git", "checkout", "--detach", commit], cwd=dest)
        print(f"{entry['id']}: pinned to {commit}")


if __name__ == "__main__":
    main()
