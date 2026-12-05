# Data

Convert and validate structured data formats.

38 tools in the catalog. 6 implemented.

Implemented tools are listed first.

## Contents

- [`csv-to-json`](#csv-to-json) (implemented)
- [`json-diff`](#json-diff) (implemented)
- [`json-formatter`](#json-formatter) (implemented)
- [`json-minifier`](#json-minifier) (implemented)
- [`json-validator`](#json-validator) (implemented)
- [`yaml-json`](#yaml-json) (implemented)
- [`csv-analyzer`](#csv-analyzer) (stub)
- [`csv-chart`](#csv-chart) (stub)
- [`csv-cleaner`](#csv-cleaner) (stub)
- [`csv-delimiter-converter`](#csv-delimiter-converter) (stub)
- [`csv-duplicates`](#csv-duplicates) (stub)
- [`csv-formatter`](#csv-formatter) (stub)
- [`csv-merge-columns`](#csv-merge-columns) (stub)
- [`csv-missing`](#csv-missing) (stub)
- [`csv-sort-filter`](#csv-sort-filter) (stub)
- [`csv-split-column`](#csv-split-column) (stub)
- [`csv-studio`](#csv-studio) (stub)
- [`csv-to-sql`](#csv-to-sql) (stub)
- [`csv-to-tsv`](#csv-to-tsv) (stub)
- [`csv-validator`](#csv-validator) (stub)
- [`json-escape`](#json-escape) (stub)
- [`json-flatten`](#json-flatten) (stub)
- [`json-path`](#json-path) (stub)
- [`json-schema`](#json-schema) (stub)
- [`json-sort-keys`](#json-sort-keys) (stub)
- [`json-studio`](#json-studio) (stub)
- [`json-to-csv`](#json-to-csv) (stub)
- [`json-to-sql`](#json-to-sql) (stub)
- [`json-to-typescript`](#json-to-typescript) (stub)
- [`json-unescape`](#json-unescape) (stub)
- [`json-unflatten`](#json-unflatten) (stub)
- [`json-viewer`](#json-viewer) (stub)
- [`mock-csv`](#mock-csv) (stub)
- [`mock-data-generator`](#mock-data-generator) (stub)
- [`percentile-calculator`](#percentile-calculator) (stub)
- [`standard-deviation`](#standard-deviation) (stub)
- [`statistics-calculator`](#statistics-calculator) (stub)
- [`tsv-to-csv`](#tsv-to-csv) (stub)

## `csv-to-json`

**CSV to JSON** (implemented)

Turn CSV rows into a JSON array of objects.

```bash
printf 'name,age\nbob,2\n' | vu run csv-to-json
```

## `json-diff`

**JSON Diff** (implemented)

Compare two JSON documents, key order ignored.

```bash
vu run json-diff '{"a":1}' '{"a":2}'
```

## `json-formatter`

**JSON Formatter** (implemented)

Beautify or minify JSON with your indentation.

```bash
printf '%s' '{"z":1,"a":2}' | vu run json-formatter
```

## `json-minifier`

**JSON Minifier** (implemented)

Remove whitespace and see the size saved.

```bash
printf '%s' '{"a":1,"b":2}' | vu run json-minifier
```

## `json-validator`

**JSON Validator** (implemented)

Find syntax errors with exact line and column.

```bash
printf '%s' '{"a":1}' | vu run json-validator
```

## `yaml-json`

**YAML ⇄ JSON** (implemented)

Convert between YAML and JSON both ways.

```bash
printf 'a: 1\n' | vu run yaml-json --to json
```

## `csv-analyzer`

**CSV Analyzer** (stub)

Column types, statistics, distributions and outliers.

```bash
vu --json run csv-analyzer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `csv-chart`

**CSV Charts** (stub)

Bar, line, histogram, scatter and pie charts.

```bash
vu --json run csv-chart
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `csv-cleaner`

**CSV Cleaner** (stub)

Trim, dedupe, rename, split and convert columns.

```bash
vu --json run csv-cleaner
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `csv-delimiter-converter`

**CSV Delimiter Converter** (stub)

Switch between comma, semicolon, tab and pipe.

```bash
vu --json run csv-delimiter-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `csv-duplicates`

**Duplicate Row Finder** (stub)

Count and remove exact duplicate rows.

```bash
vu --json run csv-duplicates
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `csv-formatter`

**CSV Formatter** (stub)

Normalize quoting, trim cells and fix line endings.

```bash
vu --json run csv-formatter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `csv-merge-columns`

**Column Merger** (stub)

Join columns into one with a separator.

```bash
vu --json run csv-merge-columns
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `csv-missing`

**Missing Value Analyzer** (stub)

Find empty cells per column at a glance.

```bash
vu --json run csv-missing
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `csv-sort-filter`

**Sort & Filter Data** (stub)

Sort by any column and filter rows instantly.

```bash
vu --json run csv-sort-filter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `csv-split-column`

**Column Splitter** (stub)

Split one column into several by a delimiter.

```bash
vu --json run csv-split-column
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `csv-studio`

**CSV Studio** (stub)

Explore, profile, clean, chart and export tabular data.

```bash
vu --json run csv-studio
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `csv-to-sql`

**CSV to SQL INSERT** (stub)

INSERT statements (and CREATE TABLE) from CSV.

```bash
vu --json run csv-to-sql
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `csv-to-tsv`

**CSV to TSV** (stub)

Comma-separated to tab-separated.

```bash
vu --json run csv-to-tsv
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `csv-validator`

**CSV Validator** (stub)

Find ragged rows, duplicate headers and parse errors.

```bash
vu --json run csv-validator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `json-escape`

**JSON Escape** (stub)

Turn text into a JSON string literal.

```bash
vu --json run json-escape
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `json-flatten`

**JSON Flatten** (stub)

Nested objects to dot-path keys.

```bash
vu --json run json-flatten
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `json-path`

**JSONPath Tester** (stub)

Query JSON with $.store.book[*].title and filters.

```bash
vu --json run json-path
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `json-schema`

**JSON Schema Generator** (stub)

Infer a JSON Schema from sample data.

```bash
vu --json run json-schema
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `json-sort-keys`

**JSON Sort Keys** (stub)

Alphabetize keys at every level.

```bash
vu --json run json-sort-keys
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `json-studio`

**JSON Studio** (stub)

Format, validate, explore and convert JSON.

```bash
vu --json run json-studio
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `json-to-csv`

**JSON to CSV** (stub)

Flatten JSON arrays into a spreadsheet.

```bash
vu --json run json-to-csv
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `json-to-sql`

**JSON to SQL INSERT** (stub)

INSERT statements from an array of JSON objects.

```bash
vu --json run json-to-sql
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `json-to-typescript`

**JSON to TypeScript** (stub)

Generate interfaces from a JSON sample.

```bash
vu --json run json-to-typescript
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `json-unescape`

**JSON Unescape** (stub)

Turn a JSON string literal back into text.

```bash
vu --json run json-unescape
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `json-unflatten`

**JSON Unflatten** (stub)

Dot-path keys back to nested JSON.

```bash
vu --json run json-unflatten
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `json-viewer`

**JSON Viewer** (stub)

Collapsible tree view for large documents.

```bash
vu --json run json-viewer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `mock-csv`

**Mock CSV Generator** (stub)

Synthetic CSV datasets from a schema.

```bash
vu --json run mock-csv
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `mock-data-generator`

**Mock Data Generator** (stub)

Synthetic users, orders and more, JSON, CSV, SQL or TypeScript.

```bash
vu --json run mock-data-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `percentile-calculator`

**Percentile Calculator** (stub)

Quartiles, IQR and P10–P99.

```bash
vu --json run percentile-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `standard-deviation`

**Standard Deviation Calculator** (stub)

Sample and population standard deviation and variance.

```bash
vu --json run standard-deviation
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `statistics-calculator`

**Statistics Calculator** (stub)

Mean, median, mode, standard deviation, percentiles and outliers.

```bash
vu --json run statistics-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `tsv-to-csv`

**TSV to CSV** (stub)

Tab-separated to comma-separated, with correct quoting.

```bash
vu --json run tsv-to-csv
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.
