# Pdf

Merge, split, and create PDFs.

58 tools in the catalog. 5 implemented.

Implemented tools are listed first.

## Contents

- [`pdf-merge`](#pdf-merge) (implemented)
- [`pdf-page-counter`](#pdf-page-counter) (implemented)
- [`pdf-split`](#pdf-split) (implemented)
- [`pdf-to-text`](#pdf-to-text) (implemented)
- [`text-to-pdf`](#text-to-pdf) (implemented)
- [`docx-to-pdf`](#docx-to-pdf) (stub)
- [`html-to-pdf`](#html-to-pdf) (stub)
- [`markdown-to-pdf`](#markdown-to-pdf) (stub)
- [`pdf-add-date`](#pdf-add-date) (stub)
- [`pdf-annotate`](#pdf-annotate) (stub)
- [`pdf-attachments`](#pdf-attachments) (stub)
- [`pdf-bates`](#pdf-bates) (stub)
- [`pdf-booklet`](#pdf-booklet) (stub)
- [`pdf-change-password`](#pdf-change-password) (stub)
- [`pdf-color-space`](#pdf-color-space) (stub)
- [`pdf-compare`](#pdf-compare) (stub)
- [`pdf-compress`](#pdf-compress) (stub)
- [`pdf-crop`](#pdf-crop) (stub)
- [`pdf-delete-blank`](#pdf-delete-blank) (stub)
- [`pdf-delete-pages`](#pdf-delete-pages) (stub)
- [`pdf-duplicate`](#pdf-duplicate) (stub)
- [`pdf-editor`](#pdf-editor) (stub)
- [`pdf-extract`](#pdf-extract) (stub)
- [`pdf-extract-odd-even`](#pdf-extract-odd-even) (stub)
- [`pdf-flatten`](#pdf-flatten) (stub)
- [`pdf-fonts`](#pdf-fonts) (stub)
- [`pdf-header-footer`](#pdf-header-footer) (stub)
- [`pdf-inspector`](#pdf-inspector) (stub)
- [`pdf-interleave`](#pdf-interleave) (stub)
- [`pdf-margins`](#pdf-margins) (stub)
- [`pdf-n-up`](#pdf-n-up) (stub)
- [`pdf-organizer`](#pdf-organizer) (stub)
- [`pdf-page-dimensions`](#pdf-page-dimensions) (stub)
- [`pdf-page-numbers`](#pdf-page-numbers) (stub)
- [`pdf-presentation`](#pdf-presentation) (stub)
- [`pdf-protect`](#pdf-protect) (stub)
- [`pdf-redact`](#pdf-redact) (stub)
- [`pdf-remove-metadata`](#pdf-remove-metadata) (stub)
- [`pdf-reorder`](#pdf-reorder) (stub)
- [`pdf-resize`](#pdf-resize) (stub)
- [`pdf-restrict`](#pdf-restrict) (stub)
- [`pdf-reverse`](#pdf-reverse) (stub)
- [`pdf-rotate`](#pdf-rotate) (stub)
- [`pdf-screenshot`](#pdf-screenshot) (stub)
- [`pdf-sign`](#pdf-sign) (stub)
- [`pdf-size-analyzer`](#pdf-size-analyzer) (stub)
- [`pdf-structure`](#pdf-structure) (stub)
- [`pdf-studio`](#pdf-studio) (stub)
- [`pdf-to-html`](#pdf-to-html) (stub)
- [`pdf-to-jpg`](#pdf-to-jpg) (stub)
- [`pdf-to-png`](#pdf-to-png) (stub)
- [`pdf-to-webp`](#pdf-to-webp) (stub)
- [`pdf-unlock`](#pdf-unlock) (stub)
- [`pdf-version`](#pdf-version) (stub)
- [`pdf-viewer`](#pdf-viewer) (stub)
- [`pdf-watermark`](#pdf-watermark) (stub)
- [`pdf-word-counter`](#pdf-word-counter) (stub)
- [`pptx-to-pdf`](#pptx-to-pdf) (stub)

## `pdf-merge`

**Merge PDF** (implemented)

Combine multiple PDFs in any order.

```bash
vu run pdf-merge a.pdf b.pdf --out merged.pdf
```

## `pdf-page-counter`

**PDF Page Counter** (implemented)

How many pages: plus paper sizes and orientation.

```bash
vu run pdf-page-counter --in doc.pdf
```

## `pdf-split`

**Split PDF** (implemented)

Split by ranges, every page or every N pages.

```bash
vu run pdf-split --in merged.pdf --out ./pages --span 1
```

## `pdf-to-text`

**PDF to Text** (implemented)

Extract the text layer from every page.

```bash
vu run pdf-to-text --in doc.pdf
```

## `text-to-pdf`

**Text to PDF** (implemented)

Turn plain text into a clean, paginated PDF.

```bash
vu run text-to-pdf "Hello Vulcan" --out hello.pdf
```

## `docx-to-pdf`

**Word to PDF** (stub)

Convert Word documents (DOCX) to PDF with selectable text.

```bash
vu --json run docx-to-pdf
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `html-to-pdf`

**HTML to PDF** (stub)

Print sanitized HTML as a PDF via your browser.

```bash
vu --json run html-to-pdf
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `markdown-to-pdf`

**Markdown to PDF** (stub)

Print Markdown as a styled PDF (any language).

```bash
vu --json run markdown-to-pdf
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-add-date`

**Add Date to PDF** (stub)

Stamp today’s (or any) date on every page.

```bash
vu --json run pdf-add-date
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-annotate`

**PDF Annotator** (stub)

Highlight, underline, draw and comment.

```bash
vu --json run pdf-annotate
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-attachments`

**PDF Attachment Extractor** (stub)

List and save files embedded inside a PDF.

```bash
vu --json run pdf-attachments
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-bates`

**Bates Numbering** (stub)

Sequential legal numbering like ACME-000001.

```bash
vu --json run pdf-bates
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-booklet`

**PDF Booklet Maker** (stub)

Impose pages for printing and folding into a booklet.

```bash
vu --json run pdf-booklet
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-change-password`

**Change PDF Password** (stub)

Replace the password or permissions of a protected PDF.

```bash
vu --json run pdf-change-password
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-color-space`

**PDF Color Space Inspector** (stub)

Image color spaces (RGB, CMYK, gray) and annotation types.

```bash
vu --json run pdf-color-space
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-compare`

**Compare PDFs** (stub)

Side-by-side, overlay, blink and difference views with per-page change scores.

```bash
vu --json run pdf-compare
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-compress`

**Compress PDF** (stub)

Reduce PDF file size locally.

```bash
vu --json run pdf-compress
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-crop`

**Crop PDF** (stub)

Trim page margins, with automatic white-space detection.

```bash
vu --json run pdf-crop
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-delete-blank`

**Remove Pages by Range** (stub)

Drop page ranges like 2-4, 9.

```bash
vu --json run pdf-delete-blank
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-delete-pages`

**Delete Pages** (stub)

Remove unwanted pages.

```bash
vu --json run pdf-delete-pages
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-duplicate`

**Duplicate Pages** (stub)

Copy pages within a document.

```bash
vu --json run pdf-duplicate
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-editor`

**PDF Editor** (stub)

Add text, images and signatures, fill forms, organize pages and redact PDFs.

```bash
vu --json run pdf-editor
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-extract`

**Extract Pages** (stub)

Pick pages and save them as a new PDF.

```bash
vu --json run pdf-extract
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-extract-odd-even`

**Extract Odd or Even Pages** (stub)

Split out odd or even pages (e.g. for duplex scans).

```bash
vu --json run pdf-extract-odd-even
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-flatten`

**Flatten PDF Form** (stub)

Turn filled-in form fields into fixed page content.

```bash
vu --json run pdf-flatten
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-fonts`

**PDF Font Inspector** (stub)

Which fonts are used, embedded or substituted.

```bash
vu --json run pdf-fonts
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-header-footer`

**PDF Header & Footer** (stub)

Add file name, dates and page numbers to the top and bottom.

```bash
vu --json run pdf-header-footer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-inspector`

**PDF Metadata** (stub)

View and edit title, author and document info.

```bash
vu --json run pdf-inspector
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-interleave`

**Merge Front & Back Scans** (stub)

Interleave two PDFs: front 1, back 1, front 2….

```bash
vu --json run pdf-interleave
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-margins`

**Add Margins to PDF** (stub)

Add white space around pages for binding or notes.

```bash
vu --json run pdf-margins
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-n-up`

**N-up PDF (Pages per Sheet)** (stub)

Put 2, 4, 6, 9 or 16 pages on each sheet to save paper.

```bash
vu --json run pdf-n-up
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-organizer`

**Page Organizer** (stub)

Visual page grid for any document.

```bash
vu --json run pdf-organizer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-page-dimensions`

**PDF Page Size & Orientation** (stub)

Exact size, paper name, rotation and boxes for every page.

```bash
vu --json run pdf-page-dimensions
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-page-numbers`

**Add Page Numbers** (stub)

Number pages with your choice of format and position.

```bash
vu --json run pdf-page-numbers
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-presentation`

**PDF Presentation Mode** (stub)

Full-screen slides with keyboard navigation.

```bash
vu --json run pdf-presentation
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-protect`

**Protect PDF** (stub)

Encrypt a PDF with a password (AES-256).

```bash
vu --json run pdf-protect
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-redact`

**Redact PDF (secure)** (stub)

Black out text so it’s truly removed, search or draw, then flatten.

```bash
vu --json run pdf-redact
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-remove-metadata`

**Remove PDF Metadata** (stub)

Strip author, software and XMP metadata.

```bash
vu --json run pdf-remove-metadata
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-reorder`

**Reorder Pages** (stub)

Drag pages into a new order.

```bash
vu --json run pdf-reorder
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-resize`

**Resize PDF Pages** (stub)

Scale pages to A4, Letter, A3, A5 or Legal.

```bash
vu --json run pdf-resize
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-restrict`

**Restrict PDF Permissions** (stub)

Block copying, editing or printing without an open password.

```bash
vu --json run pdf-restrict
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-reverse`

**Reverse Pages** (stub)

Flip the page order.

```bash
vu --json run pdf-reverse
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-rotate`

**Rotate Pages** (stub)

Turn individual pages or all of them.

```bash
vu --json run pdf-rotate
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-screenshot`

**PDF Screenshot** (stub)

Capture a region of a page as a crisp PNG.

```bash
vu --json run pdf-screenshot
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-sign`

**Sign PDF** (stub)

Draw or type a signature and place it.

```bash
vu --json run pdf-sign
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-size-analyzer`

**PDF Size Analyzer** (stub)

See what makes a PDF large: images, fonts, pages.

```bash
vu --json run pdf-size-analyzer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-structure`

**PDF Structure Inspector** (stub)

Version, pages, fonts, attachments, color spaces and annotations.

```bash
vu --json run pdf-structure
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-studio`

**PDF Studio** (stub)

Organize, annotate, sign and watermark, all in one workspace.

```bash
vu --json run pdf-studio
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-to-html`

**PDF to HTML** (stub)

Convert the text layer into simple semantic HTML.

```bash
vu --json run pdf-to-html
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-to-jpg`

**PDF to JPG** (stub)

Render pages as JPEG images.

```bash
vu --json run pdf-to-jpg
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-to-png`

**PDF to PNG** (stub)

Render pages as lossless PNG images.

```bash
vu --json run pdf-to-png
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-to-webp`

**PDF to WebP** (stub)

Render pages as WebP images (where the browser supports it).

```bash
vu --json run pdf-to-webp
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-unlock`

**Unlock PDF** (stub)

Remove a PDF’s password or printing/copying restrictions.

```bash
vu --json run pdf-unlock
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-version`

**PDF Version Checker** (stub)

PDF version, encryption, tagging and fast web view.

```bash
vu --json run pdf-version
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-viewer`

**PDF Viewer** (stub)

Fast, private PDF reading with zoom and search.

```bash
vu --json run pdf-viewer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-watermark`

**Add Watermark** (stub)

Stamp text diagonally across pages.

```bash
vu --json run pdf-watermark
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-word-counter`

**PDF Word Counter** (stub)

Words, characters, reading time and per-page counts.

```bash
vu --json run pdf-word-counter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pptx-to-pdf`

**PowerPoint to PDF** (stub)

Convert PowerPoint slides (PPTX) to a PDF, one slide per page.

```bash
vu --json run pptx-to-pdf
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.
