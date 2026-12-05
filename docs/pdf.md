# Pdf

Merge, split, and create PDFs.

5 tools.

## Contents

- [`pdf-merge`](#pdf-merge)
- [`pdf-page-counter`](#pdf-page-counter)
- [`pdf-split`](#pdf-split)
- [`pdf-to-text`](#pdf-to-text)
- [`text-to-pdf`](#text-to-pdf)

## `pdf-merge`

**Merge PDF**

Combine multiple PDFs in any order.

```bash
vu run pdf-merge a.pdf b.pdf --out merged.pdf
```

## `pdf-page-counter`

**PDF Page Counter**

How many pages: plus paper sizes and orientation.

```bash
vu run pdf-page-counter --in doc.pdf
```

## `pdf-split`

**Split PDF**

Split by ranges, every page or every N pages.

```bash
vu run pdf-split --in merged.pdf --out ./pages --span 1
```

## `pdf-to-text`

**PDF to Text**

Extract the text layer from every page.

```bash
vu run pdf-to-text --in doc.pdf
```

## `text-to-pdf`

**Text to PDF**

Turn plain text into a clean, paginated PDF.

```bash
vu run text-to-pdf "Hello Vulcan" --out hello.pdf
```
