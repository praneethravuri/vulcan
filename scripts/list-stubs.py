#!/usr/bin/env python3
"""List catalog tools that are not MustRegister'd yet."""

from __future__ import annotations

import json
import re
import sys
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def implemented() -> set[str]:
    ids: set[str] = set()
    for path in (ROOT / "internal" / "tools").rglob("register.go"):
        ids.update(re.findall(r'MustRegister\("([^"]+)"', path.read_text()))
    return ids


def main() -> int:
    tools = json.loads((ROOT / "internal" / "catalog" / "tools.json").read_text())["tools"]
    impl = implemented()
    by: dict[str, list[str]] = defaultdict(list)
    for t in tools:
        if t["id"] not in impl:
            by[t["category"]].append(t["id"])
    total = sum(len(v) for v in by.values())
    print(f"stubs={total} implemented={len(impl)} catalog={len(tools)}")
    cat = sys.argv[1] if len(sys.argv) > 1 else ""
    for c in sorted(by):
        if cat and c != cat:
            continue
        print(f"{c}\t{len(by[c])}\t{','.join(sorted(by[c]))}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
