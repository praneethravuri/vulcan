# Vulcan

Vulcan is a Go CLI named `vu`. It runs local utility tools for people, scripts, and AI agents.

Every tool has a stable kebab-case id such as `json-formatter` or `image-compress`. The docs list only tools that are implemented and runnable today.

Full tool reference: [docs/README.md](docs/README.md).

## Install

Requires Go 1.27 or newer.

`pdf-to-text`, `pdf-to-html`, and `pdf-word-counter` use Poppler's
`pdftotext`. Install `poppler` with Homebrew on macOS or `poppler-utils` on
Debian and Ubuntu. Text extraction requires a searchable text layer.

```bash
go install github.com/praneethravuri/vulcan@latest
```

From a checkout:

```bash
go build -o bin/vu .
```

## Use

```bash
vu --help
vu list --category data
vu search json
vu describe json-formatter
vu run json-formatter '{"a":1}'
echo '{"a":1}' | vu run json-minifier
vu run password-generator --length 24 --charset ascii
```

Use `vu run <tool-id> --help` or `vu describe <tool-id>` for the options
accepted by a specific tool. Use `--` after the tool ID to pass arguments
that start with a dash.

For agents and scripts, pass `--json` to get a `vu.v1` envelope on stdout:

```bash
vu list --json
vu describe hash-generator --json
vu --json run hash-generator --algo sha256 "hello"
```

See [docs/README.md](docs/README.md) for categories, each implemented tool, and copy-paste examples.

## Develop

Install [pre-commit](https://pre-commit.com/) and make sure Python 3 and Go's
`gofmt` are on your PATH. From the repository root, enable the hook and run it once over the checkout.

```bash
pre-commit install --allow-missing-config
pre-commit run --all-files
```

The hooks validate JSON and YAML, check for unresolved merge conflict markers,
check Go formatting, and check catalog consistency when catalog or registration
files change. Run `gofmt -w` on any Go files the hook lists. If catalog
normalization updates the catalog, review and stage those changes before
retrying the commit. CI runs the same hooks across all tracked files, alongside
`go vet` and `go test`.
