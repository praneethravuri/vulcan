# vulcan

`vu` is a Go CLI that exposes a catalog of local utility tools for agents, humans, and harnesses.

Tool ids are stable kebab-case slugs (`json-formatter`, `image-compress`). The registry always lists all **547** catalogued tools. Unimplemented tools return a structured stub error instead of a silent no-op.

## Install

```bash
go install github.com/praneethravuri/vulcan@latest
# or from a checkout:
go build -o bin/vu .
```

Requires Go 1.27+ (Fang v2).

## Human usage

```bash
vu --help
vu list --category text
vu search json
vu describe json-formatter
vu run json-formatter '{"a":1}'
echo '{"a":1}' | vu run json-minifier
vu run password-generator --length 24 --charset ascii
```

## Agent / JSON usage

Every `--json` response uses schema `vu.v1` on stdout. In `--json` mode, Fang does not print styled errors on stderr. Usage and flag parse failures also emit a `vu.v1` envelope with `error.code=usage` and a non-zero exit.

```bash
vu list --json
vu describe hash-generator --json
vu --json run character-counter "hello agents"
vu --json run image-border   # stub → ok:false, error.code=stub, exit 1
vu --json describe missing-tool   # ok:false, error.code=not_found, exit 1
```

Success envelope:

```json
{
  "schema": "vu.v1",
  "ok": true,
  "data": { }
}
```

Stub / failure envelope:

```json
{
  "schema": "vu.v1",
  "ok": false,
  "error": {
    "code": "stub",
    "message": "tool is catalogued but not implemented yet",
    "tool": "image-border",
    "status": "stub"
  }
}
```

Binary tool output in JSON mode may set `meta.encoding=base64` and put base64 in `data.stdout` so non-UTF-8 bytes stay intact.

## Wave status

| Wave | Status | Scope |
| --- | --- | --- |
| 0 | Done | CLI scaffold, registry, meta commands |
| 1 | Done | Text, Data, Developer, Utilities, Security |
| 2 | Done | Images (stdlib `image`) |
| 3 | Done | PDF (`pdfcpu`), file archives (stdlib) |
| 4 | Partial | Media WAV/GIF (stdlib); video/codec stubs |

### Wave 1 (implemented)

| Category | Tools |
| --- | --- |
| Text | `character-counter`, `case-converter`, `lowercase`, `uppercase`, `lorem-ipsum`, `find-replace` |
| Data | `json-formatter`, `json-validator`, `json-minifier`, `csv-to-json`, `yaml-json` |
| Developer | `base64`, `base64-decode`, `hash-generator`, `uuid-generator`, `url-encoder`, `url-decoder` |
| Utilities | `bytes-converter`, `unix-timestamp`, `timestamp-converter` |
| Security | `password-generator`, `pin-generator`, `passphrase-generator`, `random-string`, `jwt-decoder` |

### Wave 2 (implemented)

`image-dimensions`, `image-resize`, `image-rotate`, `image-flip`, `image-crop`, `grayscale-image`, `invert-image`, `image-convert`, `image-compress`.

Image I/O: `--in` / stdin in, `--out` file or base64 `stdout` with `meta.encoding=base64`. `image-convert` supports png|jpeg|gif only.

### Wave 3 (implemented)

Files (stdlib): `zip-create`, `zip-browser`, `zip-tool`, `file-hash`, `file-compare`, `file-type-detector`, `mime-lookup`.

PDF (`github.com/pdfcpu/pdfcpu`): `pdf-merge`, `pdf-split`, `pdf-page-counter`, `pdf-to-text`, `text-to-pdf`, `images-to-pdf`.

Path I/O: prefer `vu run pdf-merge a.pdf b.pdf --out out.pdf`. Binary JSON stdout uses `meta.encoding=base64`. `pdf-to-text` extracts content-stream literal/hex strings only (not a full Unicode text extract). `pdf-split` writes into `--out` with `--span` pages per file.

### Wave 4 (partial)

`tone-generator`, `noise-generator`, `dtmf-generator`, `gif-frames`, `gif-maker`, `gif-maker-media` (alias of `gif-maker`).

WAV tools write PCM16 mono (`--freq`, `--seconds`, `--rate`; `--out` or base64). `gif-frames` writes PNG frames under `--out`. `gif-maker` takes image path args and `--delay` ms. Video and lossy codec tools stay stubs (no ffmpeg).

### Wave 5 (it-tools gaps)

Developer: `chmod-calculator`, `html-entities`, `http-status`, `regex-tester`, `url-parser`, `xml-formatter`, `subnet-calculator`, `user-agent`.

Data/Text: `json-diff`, `text-diff`, `markdown-to-html` (minimal).

Utilities: `percentage-calculator`, `temperature-converter`, `roman-numerals`.

## Layout

Each implemented tool lives in its own Go file under `internal/tools/<category>/`. Shared helpers stay in sibling files such as `register.go`, `jsonutil.go`, or `image_io.go`.

```text
internal/tools/
  text/character_counter.go
  data/json_formatter.go
  developer/uuid_generator.go
  utilities/bytes_converter.go
  security/password_generator.go
  images/image_resize.go
  files/zip_create.go
  pdf/pdf_merge.go
  media/tone_generator.go
```

## Contract notes

- Zero `--length` / `--count` / `--words` values error. They do not fall back to defaults.
- `uuid-generator` supports version 4 only.
- `json-validator` rejects trailing data after the first value.
- `yaml-json` rejects multi-document YAML.
- `csv-to-json` rejects duplicate headers.
- JSON number tools keep integer digits beyond float64 precision via `json.Number`.
- `file-hash` supports sha1|sha256|sha384|sha512 only (no silent algo fallback).
- `zip-tool` requires `--out` as an extract directory.

## Develop

```bash
python3 scripts/gen-catalog.py   # rebuild internal/catalog/tools.json
go test ./...
VU_BIN=$PWD/bin/vu bash scripts/smoke.sh   # preferred offline; or let smoke build with GOTOOLCHAIN=local
```

Catalog source for generation: `docs/vulcan-catalog.md` (547 tools). Framing: `docs/vulcan-cli-framing.md`.
