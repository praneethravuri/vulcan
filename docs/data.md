# Data

Convert and validate structured data formats.

42 tools.

## Contents

- [`csv-analyzer`](#csv-analyzer)
- [`csv-chart`](#csv-chart)
- [`csv-cleaner`](#csv-cleaner)
- [`csv-delimiter-converter`](#csv-delimiter-converter)
- [`csv-duplicates`](#csv-duplicates)
- [`csv-formatter`](#csv-formatter)
- [`csv-merge-columns`](#csv-merge-columns)
- [`csv-missing`](#csv-missing)
- [`csv-sort-filter`](#csv-sort-filter)
- [`csv-split-column`](#csv-split-column)
- [`csv-studio`](#csv-studio)
- [`csv-to-json`](#csv-to-json)
- [`csv-to-sql`](#csv-to-sql)
- [`csv-to-tsv`](#csv-to-tsv)
- [`csv-validator`](#csv-validator)
- [`json-diff`](#json-diff)
- [`json-escape`](#json-escape)
- [`json-flatten`](#json-flatten)
- [`json-formatter`](#json-formatter)
- [`json-minifier`](#json-minifier)
- [`json-patch`](#json-patch)
- [`json-path`](#json-path)
- [`json-schema`](#json-schema)
- [`json-sort-keys`](#json-sort-keys)
- [`json-studio`](#json-studio)
- [`json-to-csv`](#json-to-csv)
- [`json-to-sql`](#json-to-sql)
- [`json-to-typescript`](#json-to-typescript)
- [`json-unescape`](#json-unescape)
- [`json-unflatten`](#json-unflatten)
- [`json-validator`](#json-validator)
- [`json-viewer`](#json-viewer)
- [`jsonl-json`](#jsonl-json)
- [`jsonl-validator`](#jsonl-validator)
- [`mock-csv`](#mock-csv)
- [`mock-data-generator`](#mock-data-generator)
- [`percentile-calculator`](#percentile-calculator)
- [`standard-deviation`](#standard-deviation)
- [`statistics-calculator`](#statistics-calculator)
- [`toml-json`](#toml-json)
- [`tsv-to-csv`](#tsv-to-csv)
- [`yaml-json`](#yaml-json)

## `csv-analyzer`

**CSV Analyzer**

Column types, statistics, distributions and outliers.

```bash
vu run csv-analyzer
```

## `csv-chart`

**CSV Charts**

Bar, line, histogram, scatter and pie charts.

```bash
vu run csv-chart
```

## `csv-cleaner`

**CSV Cleaner**

Trim, dedupe, rename, split and convert columns.

```bash
vu run csv-cleaner
```

## `csv-delimiter-converter`

**CSV Delimiter Converter**

Switch between comma, semicolon, tab and pipe.

```bash
vu run csv-delimiter-converter
```

## `csv-duplicates`

**Duplicate Row Finder**

Count and remove exact duplicate rows.

```bash
vu run csv-duplicates
```

## `csv-formatter`

**CSV Formatter**

Normalize quoting, trim cells and fix line endings.

```bash
vu run csv-formatter
```

## `csv-merge-columns`

**Column Merger**

Join columns into one with a separator.

```bash
vu run csv-merge-columns
```

## `csv-missing`

**Missing Value Analyzer**

Find empty cells per column at a glance.

```bash
vu run csv-missing
```

## `csv-sort-filter`

**Sort & Filter Data**

Sort by any column and filter rows instantly.

```bash
vu run csv-sort-filter
```

## `csv-split-column`

**Column Splitter**

Split one column into several by a delimiter.

```bash
vu run csv-split-column
```

## `csv-studio`

**CSV Studio**

Explore, profile, clean, chart and export tabular data.

```bash
vu run csv-studio
```

## `csv-to-json`

**CSV to JSON**

Turn CSV rows into a JSON array of objects.

```bash
printf 'name,age\nbob,2\n' | vu run csv-to-json
```

## `csv-to-sql`

**CSV to SQL INSERT**

INSERT statements (and CREATE TABLE) from CSV.

```bash
vu run csv-to-sql
```

## `csv-to-tsv`

**CSV to TSV**

Comma-separated to tab-separated.

```bash
vu run csv-to-tsv
```

## `csv-validator`

**CSV Validator**

Find ragged rows, duplicate headers and parse errors.

```bash
vu run csv-validator
```

## `json-diff`

**JSON Diff**

Compare two JSON documents, key order ignored.

```bash
vu run json-diff '{"a":1}' '{"a":2}'
```

## `json-escape`

**JSON Escape**

Turn text into a JSON string literal.

```bash
vu run json-escape
```

## `json-flatten`

**JSON Flatten**

Nested objects to dot-path keys.

```bash
vu run json-flatten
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

## `json-patch`

**JSON Patch**

Apply RFC 6902 JSON Patch operations to a local document.

```bash
vu run json-patch
```

## `json-path`

**JSONPath Tester**

Query JSON via $.key, $.arr[0], and $['quoted'] paths (no wildcards or filters).

```bash
printf '%s' '{"items":[{"n":1},{"n":2}]}' | vu run json-path --path '$.items[1].n'
```

## `json-schema`

**JSON Schema Generator**

Infer a JSON Schema from sample data.

```bash
vu run json-schema
```

## `json-sort-keys`

**JSON Sort Keys**

Alphabetize keys at every level.

```bash
vu run json-sort-keys
```

## `json-studio`

**JSON Studio**

Format, validate, explore and convert JSON.

```bash
vu run json-studio
```

## `json-to-csv`

**JSON to CSV**

Flatten JSON arrays into a spreadsheet.

```bash
vu run json-to-csv
```

## `json-to-sql`

**JSON to SQL INSERT**

INSERT statements from an array of JSON objects.

```bash
vu run json-to-sql
```

## `json-to-typescript`

**JSON to TypeScript**

Generate interfaces from a JSON sample.

```bash
vu run json-to-typescript
```

## `json-unescape`

**JSON Unescape**

Turn a JSON string literal back into text.

```bash
vu run json-unescape
```

## `json-unflatten`

**JSON Unflatten**

Dot-path keys back to nested JSON.

```bash
vu run json-unflatten
```

## `json-validator`

**JSON Validator**

Find syntax errors with exact line and column.

```bash
printf '%s' '{"a":1}' | vu run json-validator
```

## `json-viewer`

**JSON Viewer**

Collapsible tree view for large documents.

```bash
vu run json-viewer
```

## `jsonl-json`

**JSONL JSON Converter**

Convert JSON Lines to a JSON array and back.

```bash
vu run jsonl-json
```

## `jsonl-validator`

**JSONL Validator**

Validate JSON Lines with line-numbered structured errors.

```bash
vu run jsonl-validator
```

## `mock-csv`

**Mock CSV Generator**

Synthetic CSV datasets from a schema.

```bash
vu run mock-csv
```

## `mock-data-generator`

**Mock Data Generator**

Synthetic users, orders and more, JSON, CSV, SQL or TypeScript.

```bash
vu run mock-data-generator
```

## `percentile-calculator`

**Percentile Calculator**

Quartiles, IQR and P10–P99.

```bash
vu run percentile-calculator
```

## `standard-deviation`

**Standard Deviation Calculator**

Sample and population standard deviation and variance.

```bash
vu run standard-deviation
```

## `statistics-calculator`

**Statistics Calculator**

Mean, median, mode, standard deviation, percentiles and outliers.

```bash
vu run statistics-calculator
```

## `toml-json`

**TOML JSON Converter**

Convert between TOML and JSON both ways.

```bash
vu run toml-json
```

## `tsv-to-csv`

**TSV to CSV**

Tab-separated to comma-separated, with correct quoting.

```bash
vu run tsv-to-csv
```

## `yaml-json`

**YAML ⇄ JSON**

Convert between YAML and JSON both ways.

```bash
printf 'a: 1\n' | vu run yaml-json --to json
```
