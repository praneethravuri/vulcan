#!/usr/bin/env python3
"""Generate docs/ category and tool pages from the catalog and implementation set.

Usage:
  python3 scripts/gen-tool-docs.py
"""

from __future__ import annotations

import json
import re
import sys
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CATALOG = ROOT / "internal" / "catalog" / "tools.json"
DOCS = ROOT / "docs"
TOOLS_DIR = DOCS / "tools"

CATEGORY_BLURBS = {
    "text": "Transform and analyze plain text.",
    "data": "Convert and validate structured data formats.",
    "developer": "Encoding, hashing, URLs, and other developer utilities.",
    "utilities": "Everyday converters and calculators.",
    "security": "Password, PIN, and token helpers that run locally.",
    "images": "Resize, convert, and inspect images with Go's image packages.",
    "files": "Archives, hashes, and file type detection.",
    "pdf": "Merge, split, and create PDFs.",
    "media": "Generate simple audio and GIF output without ffmpeg.",
    "design": "Design helpers. Most entries are still stubs.",
    "business": "Business and finance helpers. Most entries are still stubs.",
    "social": "Social and content helpers. Most entries are still stubs.",
}

# Observable CLI examples for implemented tools. Keep one primary command each.
EXAMPLES: dict[str, str] = {
    "character-counter": 'vu run character-counter "hello world"',
    "case-converter": 'vu run case-converter --case camel "hello_world"',
    "lowercase": 'vu run lowercase "ABC"',
    "uppercase": 'vu run uppercase "abc"',
    "lorem-ipsum": "vu run lorem-ipsum --count 2",
    "find-replace": 'vu run find-replace --find foo --replace bar "foo bar"',
    "markdown-to-html": 'vu run markdown-to-html "# Hello"',
    "text-diff": 'vu run text-diff "one line" "two line"',
    "json-formatter": "printf '%s' '{\"z\":1,\"a\":2}' | vu run json-formatter",
    "json-validator": "printf '%s' '{\"a\":1}' | vu run json-validator",
    "json-minifier": "printf '%s' '{\"a\":1,\"b\":2}' | vu run json-minifier",
    "csv-to-json": "printf 'name,age\\nbob,2\\n' | vu run csv-to-json",
    "yaml-json": "printf 'a: 1\\n' | vu run yaml-json --to json",
    "json-diff": "vu run json-diff '{\"a\":1}' '{\"a\":2}'",
    "base64": 'vu run base64 "hi"',
    "base64-decode": 'vu run base64-decode "aGk="',
    "hash-generator": 'vu run hash-generator --algo sha256 "abc"',
    "uuid-generator": "vu run uuid-generator --count 1",
    "url-encoder": 'vu run url-encoder "a b"',
    "url-decoder": 'vu run url-decoder "a%20b"',
    "url-parser": 'vu run url-parser "https://example.com/path?q=1#f"',
    "chmod-calculator": "vu run chmod-calculator 755",
    "html-entities": 'vu run html-entities --mode encode "<a>"',
    "http-status": "vu run http-status 404",
    "regex-tester": 'vu run regex-tester --pattern "[0-9]+" "abc123"',
    "xml-formatter": "printf '%s' '<root><a/></root>' | vu run xml-formatter",
    "subnet-calculator": "vu run subnet-calculator 10.0.0.5/24",
    "user-agent": 'vu run user-agent "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"',
    "file-hash": "vu run file-hash --in README.md --algo sha256",
    "mime-lookup": "vu run mime-lookup .png",
    "jwt-decoder": 'vu run jwt-decoder "eyJhbGciOiJub25lIn0.eyJzdWIiOiIxIn0."',
    "unix-timestamp": "vu run unix-timestamp",
    "timestamp-converter": "vu run timestamp-converter 1700000000",
    "random-string": "vu run random-string --length 16 --charset hex",
    "bytes-converter": 'vu run bytes-converter "1024"',
    "percentage-calculator": "vu run percentage-calculator --mode of --a 25 --b 200",
    "temperature-converter": "vu run temperature-converter --from C --to F 0",
    "roman-numerals": "vu run roman-numerals --to roman 42",
    "password-generator": "vu run password-generator --length 24 --charset ascii",
    "pin-generator": "vu run pin-generator --length 4",
    "passphrase-generator": "vu run passphrase-generator --count 4",
    "image-dimensions": "vu run image-dimensions --in photo.png",
    "image-resize": "vu run image-resize --in photo.png --out out.png --width 200 --height 200",
    "image-rotate": "vu run image-rotate --in photo.png --out out.png --angle 90",
    "image-flip": "vu run image-flip --in photo.png --out out.png --direction h",
    "image-crop": "vu run image-crop --in photo.png --out out.png --x 0 --y 0 --width 100 --height 100",
    "grayscale-image": "vu run grayscale-image --in photo.png --out gray.png",
    "invert-image": "vu run invert-image --in photo.png --out inv.png",
    "image-convert": "vu run image-convert --in photo.png --out photo.jpg --format jpeg --quality 85",
    "image-compress": "vu run image-compress --in photo.png --out small.jpg --quality 70",
    "gif-maker": "vu run gif-maker --delay 100 --out out.gif frame1.png frame2.png",
    "gif-frames": "vu run gif-frames --in anim.gif --out ./frames",
    "gif-maker-media": "vu run gif-maker-media --delay 50 --out out.gif a.png b.png",
    "images-to-pdf": "vu run images-to-pdf --in photo.png --out pages.pdf",
    "zip-create": "vu run zip-create a.txt b.txt --out archive.zip",
    "zip-browser": "vu run zip-browser --in archive.zip",
    "zip-tool": "vu run zip-tool --in archive.zip --out ./extracted",
    "file-compare": "vu run file-compare a.txt b.txt",
    "file-type-detector": "vu run file-type-detector --in archive.zip",
    "pdf-merge": "vu run pdf-merge a.pdf b.pdf --out merged.pdf",
    "pdf-split": "vu run pdf-split --in merged.pdf --out ./pages --span 1",
    "pdf-page-counter": "vu run pdf-page-counter --in doc.pdf",
    "pdf-to-text": "vu run pdf-to-text --in doc.pdf",
    "text-to-pdf": 'vu run text-to-pdf "Hello Vulcan" --out hello.pdf',
    "tone-generator": "vu run tone-generator --freq 440 --seconds 0.5 --rate 44100 --out tone.wav",
    "noise-generator": "vu run noise-generator --seconds 0.5 --rate 44100 --out noise.wav",
    "dtmf-generator": 'vu run dtmf-generator --seconds 0.1 --rate 8000 --out dtmf.wav "12#"',
}


def implemented_ids() -> set[str]:
    ids: set[str] = set()
    for path in (ROOT / "internal" / "tools").rglob("register.go"):
        text = path.read_text()
        ids.update(re.findall(r'MustRegister\("([^"]+)"', text))
    return ids


def load_tools() -> list[dict]:
    data = json.loads(CATALOG.read_text())
    return data["tools"]


def stub_example(tool_id: str) -> str:
    return f"vu --json run {tool_id}"


def write_tool_page(tool: dict, implemented: bool) -> None:
    tool_id = tool["id"]
    name = tool["name"]
    desc = tool["description"].rstrip(".")
    cats = tool.get("categories") or [tool["category"]]
    status = "implemented" if implemented else "stub"
    example = EXAMPLES.get(tool_id) if implemented else stub_example(tool_id)

    cat_links = ", ".join(f"[`{c}`](../{c}.md)" for c in cats)
    lines = [
        f"# {name}",
        "",
        f"**Id:** `{tool_id}`  ",
        f"**Status:** {status}  ",
        f"**Categories:** {cat_links}",
        "",
        f"{desc}.",
        "",
        "## Example",
        "",
        "```bash",
        example,
        "```",
        "",
    ]
    if not implemented:
        lines.extend(
            [
                "This tool is catalogued but not implemented yet.",
                "In `--json` mode the command exits nonzero with `error.code=stub`.",
                "",
            ]
        )
    (TOOLS_DIR / f"{tool_id}.md").write_text("\n".join(lines))


def write_category_page(category: str, tools: list[dict], impl: set[str]) -> None:
    blurb = CATEGORY_BLURBS.get(category, f"Tools in the {category} category.")
    tools = sorted(tools, key=lambda t: t["id"])
    n_impl = sum(1 for t in tools if t["id"] in impl)
    lines = [
        f"# {category.title()}",
        "",
        blurb,
        "",
        f"{len(tools)} tools in the catalog. {n_impl} implemented.",
        "",
        "| Id | Name | Status |",
        "| --- | --- | --- |",
    ]
    for t in tools:
        status = "implemented" if t["id"] in impl else "stub"
        lines.append(
            f"| [`{t['id']}`](tools/{t['id']}.md) | {t['name']} | {status} |"
        )
    lines.append("")
    (DOCS / f"{category}.md").write_text("\n".join(lines))


def write_docs_index(by_cat: dict[str, list[dict]], impl: set[str], total: int) -> None:
    lines = [
        "# Vulcan documentation",
        "",
        "`vu` is the Vulcan CLI. This directory documents every catalogued tool by category.",
        "",
        "## Run tools",
        "",
        "```bash",
        "vu list --category text",
        "vu search json",
        "vu describe json-formatter",
        "vu run json-formatter '{\"a\":1}'",
        "echo '{\"a\":1}' | vu run json-minifier",
        "vu --json run character-counter \"hello\"",
        "```",
        "",
        "Use `--json` for a `vu.v1` envelope on stdout. Stub tools return `error.code=stub` and exit 1.",
        "Binary outputs in JSON mode may set `meta.encoding=base64` with base64 in `data.stdout`.",
        "",
        "## Categories",
        "",
        "| Category | Tools | Implemented |",
        "| --- | ---: | ---: |",
    ]
    for cat in sorted(by_cat):
        tools = by_cat[cat]
        n_impl = sum(1 for t in tools if t["id"] in impl)
        lines.append(
            f"| [{cat}]({cat}.md) | {len(tools)} | {n_impl} |"
        )
    lines.extend(
        [
            "",
            f"Catalog size: **{total}** tools. Implemented: **{len(impl)}**.",
            "",
            "Tool pages live under [`tools/`](tools/).",
            "",
            "## Regenerating",
            "",
            "```bash",
            "python3 scripts/gen-tool-docs.py",
            "```",
            "",
            "Catalog JSON comes from `python3 scripts/gen-catalog.py` using `docs/vulcan-catalog.md`.",
            "",
            "## Design notes",
            "",
            "Historical CLI framing: [vulcan-cli-framing.md](vulcan-cli-framing.md).",
            "",
        ]
    )
    (DOCS / "README.md").write_text("\n".join(lines))


def main() -> int:
    tools = load_tools()
    impl = implemented_ids()
    missing_examples = sorted(impl - set(EXAMPLES))
    if missing_examples:
        print("missing EXAMPLES for:", ", ".join(missing_examples), file=sys.stderr)
        return 1

    TOOLS_DIR.mkdir(parents=True, exist_ok=True)
    for old in TOOLS_DIR.glob("*.md"):
        old.unlink()
    for old in DOCS.glob("*.md"):
        if old.name in {"vulcan-catalog.md", "vulcan-cli-framing.md", "README.md"}:
            continue
        if old.stem in CATEGORY_BLURBS or old.name.endswith(".md"):
            # only remove generated category pages we own
            if old.stem in CATEGORY_BLURBS:
                old.unlink()

    by_cat: dict[str, list[dict]] = defaultdict(list)
    for t in tools:
        by_cat[t["category"]].append(t)
        write_tool_page(t, t["id"] in impl)

    for cat, group in by_cat.items():
        write_category_page(cat, group, impl)

    write_docs_index(by_cat, impl, len(tools))
    print(f"wrote {len(tools)} tool pages across {len(by_cat)} categories")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
