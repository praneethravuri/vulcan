# Vulcan documentation

`vu` is the Vulcan CLI. This directory documents every catalogued tool by category.

## Run tools

```bash
vu list --category text
vu search json
vu describe json-formatter
vu run json-formatter '{"a":1}'
echo '{"a":1}' | vu run json-minifier
vu --json run character-counter "hello"
```

Use `--json` for a `vu.v1` envelope on stdout. Stub tools return `error.code=stub` and exit 1.
Binary outputs in JSON mode may set `meta.encoding=base64` with base64 in `data.stdout`.

## Categories

| Category | Tools | Implemented |
| --- | ---: | ---: |
| [business](business.md) | 20 | 0 |
| [data](data.md) | 38 | 6 |
| [design](design.md) | 21 | 0 |
| [developer](developer.md) | 109 | 22 |
| [files](files.md) | 12 | 5 |
| [images](images.md) | 99 | 12 |
| [media](media.md) | 35 | 2 |
| [pdf](pdf.md) | 58 | 5 |
| [security](security.md) | 8 | 3 |
| [social](social.md) | 16 | 0 |
| [text](text.md) | 50 | 6 |
| [utilities](utilities.md) | 81 | 6 |

Catalog size: **547** tools. Implemented: **67**.

Tool pages live under [`tools/`](tools/).

## Regenerating

```bash
python3 scripts/gen-tool-docs.py
```

Catalog JSON comes from `python3 scripts/gen-catalog.py` using `docs/vulcan-catalog.md`.

## Design notes

Historical CLI framing: [vulcan-cli-framing.md](vulcan-cli-framing.md).
