# Data

Convert and validate structured data formats.

6 tools.

## Contents

- [`csv-to-json`](#csv-to-json)
- [`json-diff`](#json-diff)
- [`json-formatter`](#json-formatter)
- [`json-minifier`](#json-minifier)
- [`json-validator`](#json-validator)
- [`yaml-json`](#yaml-json)

## `csv-to-json`

**CSV to JSON**

Turn CSV rows into a JSON array of objects.

```bash
printf 'name,age\nbob,2\n' | vu run csv-to-json
```

## `json-diff`

**JSON Diff**

Compare two JSON documents, key order ignored.

```bash
vu run json-diff '{"a":1}' '{"a":2}'
```

## `json-formatter`

**JSON Formatter**

Beautify or minify JSON with your indentation.

```bash
printf '%s' '{"z":1,"a":2}' | vu run json-formatter
```

## `json-minifier`

**JSON Minifier**

Remove whitespace and see the size saved.

```bash
printf '%s' '{"a":1,"b":2}' | vu run json-minifier
```

## `json-validator`

**JSON Validator**

Find syntax errors with exact line and column.

```bash
printf '%s' '{"a":1}' | vu run json-validator
```

## `yaml-json`

**YAML ⇄ JSON**

Convert between YAML and JSON both ways.

```bash
printf 'a: 1\n' | vu run yaml-json --to json
```
