#!/usr/bin/env python3
"""Generate internal/catalog/tools.json from the agent-tools catalog markdown.

Rerun:
  python3 scripts/gen-catalog.py [/path/to/agent-tools-catalog.md]
"""

from __future__ import annotations

import json
import re
import sys
from collections import OrderedDict
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DEFAULT_SRC = ROOT / "docs" / "agent-tools-catalog.md"
OUT = ROOT / "internal" / "catalog" / "tools.json"

HEADING_RE = re.compile(r"^## (.+)$")
TOOL_RE = re.compile(r"^- \*\*(.+?)\*\* — (.+)$")
URL_RE = re.compile(r"(?:https://[^/\s]+)?/tools/([^/]+)/")
ALSO_RE = re.compile(r"\s*_?\(also listed under:.*?\)_?\s*$")


def parse(md: str) -> list[dict]:
    tools: OrderedDict[str, dict] = OrderedDict()
    cur: str | None = None
    pending: dict | None = None

    for line in md.splitlines():
        hm = HEADING_RE.match(line)
        if hm:
            name = hm.group(1).strip()
            cur = None if name == "Overview" else name.lower()
            pending = None
            continue
        if cur is None:
            continue

        tm = TOOL_RE.match(line)
        if tm:
            pending = {
                "name": tm.group(1).strip(),
                "description": ALSO_RE.sub("", tm.group(2)).strip(),
                "category": cur,
            }
            continue

        um = URL_RE.search(line)
        if um and pending:
            slug = um.group(1)
            if slug not in tools:
                tools[slug] = {
                    "id": slug,
                    "name": pending["name"],
                    "description": pending["description"],
                    "category": pending["category"],
                    "categories": [pending["category"]],
                    "status": "stub",
                }
            else:
                cat = pending["category"]
                if cat not in tools[slug]["categories"]:
                    tools[slug]["categories"].append(cat)
            pending = None

    return list(tools.values())


def main() -> int:
    src = Path(sys.argv[1]) if len(sys.argv) > 1 else DEFAULT_SRC
    if not src.is_file():
        print(f"catalog source not found: {src}", file=sys.stderr)
        return 1

    tools = parse(src.read_text(encoding="utf-8"))
    if len(tools) != 547:
        print(f"expected 547 tools, got {len(tools)}", file=sys.stderr)
        return 1

    OUT.parent.mkdir(parents=True, exist_ok=True)
    payload = {
        "schema": "at.catalog.v1",
        "source": "agent-tools-catalog",
        "count": len(tools),
        "tools": tools,
    }
    OUT.write_text(json.dumps(payload, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    print(f"wrote {OUT} ({len(tools)} tools)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
