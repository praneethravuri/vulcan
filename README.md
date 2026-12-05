# agent-tools

`at` is a Go CLI that exposes a catalog of local utility tools for agents, humans, and harnesses.

Tool ids are stable kebab-case slugs (`json-formatter`, `image-compress`). The registry always lists all **547** catalogued tools. Unimplemented tools return a structured stub error instead of a silent no-op.

## Install

```bash
go install github.com/praneethravuri/agent-tools@latest
# or from a checkout:
go build -o bin/at .
```

Requires Go 1.25+ (Fang v2).

## Human usage

```bash
at --help
at list --category text
at search json
at describe json-formatter
at run json-formatter '{"a":1}'
echo '{"a":1}' | at run json-minifier
at run password-generator --length 24 --charset ascii
```

## Agent / JSON usage

Every `--json` response uses schema `at.v1`:

```bash
at list --json
at describe hash-generator --json
at --json run character-counter "hello agents"
at --json run image-border   # stub → ok:false, error.code=stub
```

Success envelope:

```json
{
  "schema": "at.v1",
  "ok": true,
  "data": { }
}
```

Stub / failure envelope:

```json
{
  "schema": "at.v1",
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

Catalog source for generation: `docs/agent-tools-catalog.md` (547 tools). Framing: `docs/agent-tools-cli-framing.md`.
