# Vulcan

Vulcan is a Go CLI named `vu`. It runs local utility tools for people, scripts, and AI agents.

Every tool has a stable kebab-case id such as `json-formatter` or `image-compress`. The docs list only tools that are implemented and runnable today.

Full tool reference: [docs/README.md](docs/README.md).

## Install

Requires Go 1.27 or newer.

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

For agents and scripts, pass `--json` to get a `vu.v1` envelope on stdout:

```bash
vu list --json
vu describe hash-generator --json
vu --json run hash-generator --algo sha256 "hello"
```

See [docs/README.md](docs/README.md) for categories, each implemented tool, and copy-paste examples.
