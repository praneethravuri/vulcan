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

Every `--json` response uses schema `vu.v1`:

```bash
vu list --json
vu describe hash-generator --json
vu --json run character-counter "hello agents"
vu --json run image-border   # stub → ok:false, error.code=stub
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

## Wave 1 (implemented)

| Category | Tools |
| --- | --- |
| Text | `character-counter`, `case-converter`, `lowercase`, `uppercase`, `lorem-ipsum`, `find-replace` |
| Data | `json-formatter`, `json-validator`, `json-minifier`, `csv-to-json`, `yaml-json` |
| Developer | `base64`, `base64-decode`, `hash-generator`, `uuid-generator`, `url-encoder`, `url-decoder` |
| Utilities | `bytes-converter`, `unix-timestamp`, `timestamp-converter` |
| Security | `password-generator`, `pin-generator`, `passphrase-generator`, `random-string`, `jwt-decoder` |

## Develop

```bash
python3 scripts/gen-catalog.py   # rebuild internal/catalog/tools.json
go test ./...
bash scripts/smoke.sh
```

Catalog source for generation: `docs/vulcan-catalog.md` (547 tools). Framing: `docs/vulcan-cli-framing.md`.
