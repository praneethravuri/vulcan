# Vulcan documentation

`vu` is the Vulcan CLI. Each category page lists the tools that are implemented today, with a short description and an example.

## Run tools

```bash
vu list --category data
vu search json
vu describe json-formatter
vu run json-formatter '{"a":1}'
echo '{"a":1}' | vu run json-minifier
vu --json run hash-generator --algo sha256 "hello"
```

Use `--json` for a `vu.v1` envelope on stdout.
Binary outputs in JSON mode may set `meta.encoding=base64` with base64 in `data.stdout`.

## Categories

| Category | Tools |
| --- | ---: |
| [data](data.md) | 39 |
| [design](design.md) | 17 |
| [developer](developer.md) | 93 |
| [files](files.md) | 14 |
| [images](images.md) | 45 |
| [media](media.md) | 13 |
| [pdf](pdf.md) | 22 |
| [security](security.md) | 7 |

Implemented tools documented: **250**.

## Regenerating

```bash
python3 scripts/gen-tool-docs.py
```

Catalog source of truth: `internal/catalog/tools.json` (normalize with `python3 scripts/gen-catalog.py`).

## Design notes

Historical CLI framing: [vulcan-cli-framing.md](vulcan-cli-framing.md).
