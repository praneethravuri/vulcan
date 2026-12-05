# Files

Archives, hashes, and file type detection.

5 tools.

## Contents

- [`file-compare`](#file-compare)
- [`file-type-detector`](#file-type-detector)
- [`zip-browser`](#zip-browser)
- [`zip-create`](#zip-create)
- [`zip-tool`](#zip-tool)

## `file-compare`

**File Compare**

Check whether two files are byte-for-byte identical.

```bash
vu run file-compare a.txt b.txt
```

## `file-type-detector`

**File Type Detector**

Identify a file by its contents, not its name.

```bash
vu run file-type-detector --in archive.zip
```

## `zip-browser`

**Archive Browser**

Look inside ZIP files without extracting.

```bash
vu run zip-browser --in archive.zip
```

## `zip-create`

**ZIP Creator**

Bundle files and folders into a ZIP.

```bash
vu run zip-create a.txt b.txt --out archive.zip
```

## `zip-tool`

**ZIP Extractor**

Browse a ZIP and extract selected files.

```bash
vu run zip-tool --in archive.zip --out ./extracted
```
