# Pdf

Merge, split, and create PDFs. The text, HTML, and word-count tools require Poppler's `pdftotext` and a searchable text layer.

22 tools.

## Contents

- [`pdf-compare`](#pdf-compare)
- [`pdf-delete-pages`](#pdf-delete-pages)
- [`pdf-duplicate`](#pdf-duplicate)
- [`pdf-extract`](#pdf-extract)
- [`pdf-extract-odd-even`](#pdf-extract-odd-even)
- [`pdf-inspector`](#pdf-inspector)
- [`pdf-merge`](#pdf-merge)
- [`pdf-page-counter`](#pdf-page-counter)
- [`pdf-page-dimensions`](#pdf-page-dimensions)
- [`pdf-protect`](#pdf-protect)
- [`pdf-render`](#pdf-render)
- [`pdf-reorder`](#pdf-reorder)
- [`pdf-reverse`](#pdf-reverse)
- [`pdf-rotate`](#pdf-rotate)
- [`pdf-split`](#pdf-split)
- [`pdf-to-html`](#pdf-to-html)
- [`pdf-to-text`](#pdf-to-text)
- [`pdf-unlock`](#pdf-unlock)
- [`pdf-validate`](#pdf-validate)
- [`pdf-watermark`](#pdf-watermark)
- [`pdf-word-counter`](#pdf-word-counter)
- [`text-to-pdf`](#text-to-pdf)

## `pdf-compare`

**Compare PDFs**

Side-by-side, overlay, blink and difference views with per-page change scores.

```bash
vu run pdf-compare
```

## `pdf-delete-pages`

**Delete Pages**

Remove unwanted pages.

```bash
vu run pdf-delete-pages
```

## `pdf-duplicate`

**Duplicate Pages**

Copy pages within a document.

```bash
vu run pdf-duplicate
```

## `pdf-extract`

**Extract Pages**

Pick pages and save them as a new PDF.

```bash
vu run pdf-extract
```

## `pdf-extract-odd-even`

**Extract Odd or Even Pages**

Split out odd or even pages (e.g. for duplex scans).

```bash
vu run pdf-extract-odd-even
```

## `pdf-inspector`

**PDF Metadata**

View and edit title, author and document info.

```bash
vu run pdf-inspector
```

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

## `pdf-page-dimensions`

**PDF Page Size & Orientation**

Exact size, paper name, rotation and boxes for every page.

```bash
vu run pdf-page-dimensions
```

## `pdf-protect`

**Protect PDF**

Encrypt a PDF with a password (AES-256).

```bash
vu run pdf-protect
```

## `pdf-render`

**PDF Render**

Optionally render selected PDF pages to images.

```bash
vu run pdf-render
```

## `pdf-reorder`

**Reorder Pages**

Drag pages into a new order.

```bash
vu run pdf-reorder
```

## `pdf-reverse`

**Reverse Pages**

Flip the page order.

```bash
vu run pdf-reverse
```

## `pdf-rotate`

**Rotate Pages**

Turn individual pages or all of them.

```bash
vu run pdf-rotate
```

## `pdf-split`

**Split PDF**

Split by ranges, every page or every N pages.

```bash
vu run pdf-split --in merged.pdf --out ./pages --span 1
```

## `pdf-to-html`

**PDF to HTML**

Convert the text layer into simple semantic HTML.

```bash
vu run pdf-to-html --in doc.pdf
```

## `pdf-to-text`

**PDF to Text**

Extract the text layer from every page.

```bash
vu run pdf-to-text --in doc.pdf
```

## `pdf-unlock`

**Unlock PDF**

Remove a PDF’s password or printing/copying restrictions.

```bash
vu run pdf-unlock
```

## `pdf-validate`

**PDF Validate**

Structural PDF validation with JSON warnings.

```bash
vu run pdf-validate
```

## `pdf-watermark`

**Add Watermark**

Stamp text diagonally across pages.

```bash
vu run pdf-watermark
```

## `pdf-word-counter`

**PDF Word Counter**

Words, characters, reading time and per-page counts.

```bash
vu run pdf-word-counter --in doc.pdf
```

## `text-to-pdf`

**Text to PDF**

Turn plain text into a clean, paginated PDF.

```bash
vu run text-to-pdf "Hello Vulcan" --out hello.pdf
```
