# Files

Archives, hashes, and file type detection.

12 tools.

## Contents

- [`batch-rename`](#batch-rename)
- [`decrypt-file`](#decrypt-file)
- [`duplicate-files`](#duplicate-files)
- [`encrypt-file`](#encrypt-file)
- [`file-compare`](#file-compare)
- [`file-inspector`](#file-inspector)
- [`file-size-analyzer`](#file-size-analyzer)
- [`file-type-detector`](#file-type-detector)
- [`folder-inspector`](#folder-inspector)
- [`zip-browser`](#zip-browser)
- [`zip-create`](#zip-create)
- [`zip-tool`](#zip-tool)

## `batch-rename`

**Batch Rename**

Rename many files with patterns, then download as ZIP.

```bash
vu run batch-rename
```

## `decrypt-file`

**Decrypt File**

Open a .enc file encrypted with Encrypt File.

```bash
vu run decrypt-file
```

## `duplicate-files`

**Duplicate File Finder**

Find identical files by content hash.

```bash
vu run duplicate-files
```

## `encrypt-file`

**Encrypt File**

Lock any file with a password (AES-256-GCM).

```bash
vu run encrypt-file
```

## `file-compare`

**File Compare**

Check whether two files are byte-for-byte identical.

```bash
vu run file-compare a.txt b.txt
```

## `file-inspector`

**File Inspector**

Type, signature, metadata and hex for any file.

```bash
vu run file-inspector
```

## `file-size-analyzer`

**File Size Analyzer**

See what takes up space in a folder.

```bash
vu run file-size-analyzer
```

## `file-type-detector`

**File Type Detector**

Identify a file by its contents, not its name.

```bash
vu run file-type-detector --in archive.zip
```

## `folder-inspector`

**Folder Overview**

Count files by type across a dropped folder.

```bash
vu run folder-inspector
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
