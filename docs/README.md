# Vulcan documentation

`vu` is the Vulcan CLI. Each category page lists the tools that are implemented today, with a short description and an example.

## Run tools

```bash
vu list --category text
vu search json
vu describe json-formatter
vu run json-formatter '{"a":1}'
echo '{"a":1}' | vu run json-minifier
vu --json run character-counter "hello"
```

Use `--json` for a `vu.v1` envelope on stdout.
Binary outputs in JSON mode may set `meta.encoding=base64` with base64 in `data.stdout`.

## Categories

| Category | Tools |
| --- | ---: |
| [data](data.md) | 6 |
| [developer](developer.md) | 22 |
| [files](files.md) | 5 |
| [images](images.md) | 12 |
| [media](media.md) | 2 |
| [pdf](pdf.md) | 5 |
| [security](security.md) | 3 |
| [text](text.md) | 6 |
| [utilities](utilities.md) | 6 |

Implemented tools documented: **67**.

## Regenerating

```bash
python3 scripts/gen-tool-docs.py
```

Catalog JSON comes from `python3 scripts/gen-catalog.py` using `docs/vulcan-catalog.md`.

## Design notes

Historical CLI framing: [vulcan-cli-framing.md](vulcan-cli-framing.md).
