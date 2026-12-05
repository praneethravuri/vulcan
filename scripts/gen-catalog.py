#!/usr/bin/env python3
"""Normalize and validate internal/catalog/tools.json.

tools.json is the catalog source of truth. This script does not read
docs/vulcan-catalog.md. It sorts tools by id, rewrites count, and checks
that every MustRegister / MustRegisterUnavailable id appears in the catalog
and that every catalog id is registered.

Rerun:
  python3 scripts/gen-catalog.py
"""

from __future__ import annotations

import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "internal" / "catalog" / "tools.json"
TOOLS_DIR = ROOT / "internal" / "tools"
REGISTER_RE = re.compile(r'MustRegister\("([^"]+)"')
UNAVAILABLE_RE = re.compile(r'MustRegisterUnavailable\("([^"]+)"')


def registered_ids() -> tuple[set[str], set[str]]:
    ids: set[str] = set()
    banned: set[str] = set()
    for path in TOOLS_DIR.rglob("register.go"):
        text = path.read_text(encoding="utf-8")
        ids.update(REGISTER_RE.findall(text))
        banned.update(UNAVAILABLE_RE.findall(text))
    return ids, banned


def main() -> int:
    if not OUT.is_file():
        print(f"catalog not found: {OUT}", file=sys.stderr)
        return 1

    data = json.loads(OUT.read_text(encoding="utf-8"))
    tools = data.get("tools")
    if not isinstance(tools, list) or not tools:
        print("catalog tools list is empty", file=sys.stderr)
        return 1

    for t in tools:
        if not isinstance(t, dict) or not t.get("id"):
            print(f"invalid tool entry: {t!r}", file=sys.stderr)
            return 1

    tools = sorted(tools, key=lambda t: t["id"])
    seen: set[str] = set()
    for t in tools:
        tid = t["id"]
        if tid in seen:
            print(f"duplicate catalog id {tid}", file=sys.stderr)
            return 1
        seen.add(tid)
        t["status"] = "implemented"
        cats = t.get("categories") or []
        for banned in ("business", "social", "utilities", "text"):
            if t.get("category") == banned or banned in cats:
                print(f"{tid}: banned category {banned!r}", file=sys.stderr)
                return 1

    data["schema"] = "vu.catalog.v1"
    data["source"] = "vulcan-catalog"
    data["count"] = len(tools)
    data["tools"] = tools
    OUT.write_text(json.dumps(data, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")

    reg, banned = registered_ids()
    if banned:
        print(
            "MustRegisterUnavailable is banned; remove these ids from the catalog instead:",
            ", ".join(sorted(banned)),
            file=sys.stderr,
        )
        return 1
    missing_reg = sorted(seen - reg)
    missing_cat = sorted(reg - seen)
    if missing_reg:
        print("catalog ids not registered:", ", ".join(missing_reg), file=sys.stderr)
        return 1
    if missing_cat:
        print("registered ids missing from catalog:", ", ".join(missing_cat), file=sys.stderr)
        return 1

    print(f"wrote {OUT} ({len(tools)} tools; register match ok)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
