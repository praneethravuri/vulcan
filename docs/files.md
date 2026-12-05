# Files

Archives, hashes, and file type detection.

12 tools in the catalog. 5 implemented.

Implemented tools are listed first.

## Contents

- [`file-compare`](#file-compare) (implemented)
- [`file-type-detector`](#file-type-detector) (implemented)
- [`zip-browser`](#zip-browser) (implemented)
- [`zip-create`](#zip-create) (implemented)
- [`zip-tool`](#zip-tool) (implemented)
- [`batch-rename`](#batch-rename) (stub)
- [`decrypt-file`](#decrypt-file) (stub)
- [`duplicate-files`](#duplicate-files) (stub)
- [`encrypt-file`](#encrypt-file) (stub)
- [`file-inspector`](#file-inspector) (stub)
- [`file-size-analyzer`](#file-size-analyzer) (stub)
- [`folder-inspector`](#folder-inspector) (stub)

## `file-compare`

**File Compare** (implemented)

Check whether two files are byte-for-byte identical.

```bash
vu run file-compare a.txt b.txt
```

## `file-type-detector`

**File Type Detector** (implemented)

Identify a file by its contents, not its name.

```bash
vu run file-type-detector --in archive.zip
```

## `zip-browser`

**Archive Browser** (implemented)

Look inside ZIP files without extracting.

```bash
vu run zip-browser --in archive.zip
```

## `zip-create`

**ZIP Creator** (implemented)

Bundle files and folders into a ZIP.

```bash
vu run zip-create a.txt b.txt --out archive.zip
```

## `zip-tool`

**ZIP Extractor** (implemented)

Browse a ZIP and extract selected files.

```bash
vu run zip-tool --in archive.zip --out ./extracted
```

## `batch-rename`

**Batch Rename** (stub)

Rename many files with patterns, then download as ZIP.

```bash
vu --json run batch-rename
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `decrypt-file`

**Decrypt File** (stub)

Open a .enc file encrypted with Encrypt File.

```bash
vu --json run decrypt-file
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `duplicate-files`

**Duplicate File Finder** (stub)

Find identical files by content hash.

```bash
vu --json run duplicate-files
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `encrypt-file`

**Encrypt File** (stub)

Lock any file with a password (AES-256-GCM).

```bash
vu --json run encrypt-file
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `file-inspector`

**File Inspector** (stub)

Type, signature, metadata and hex for any file.

```bash
vu --json run file-inspector
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `file-size-analyzer`

**File Size Analyzer** (stub)

See what takes up space in a folder.

```bash
vu --json run file-size-analyzer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `folder-inspector`

**Folder Overview** (stub)

Count files by type across a dropped folder.

```bash
vu --json run folder-inspector
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.
