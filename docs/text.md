# Text

Transform and analyze plain text.

50 tools in the catalog. 6 implemented.

Implemented tools are listed first.

## Contents

- [`case-converter`](#case-converter) (implemented)
- [`character-counter`](#character-counter) (implemented)
- [`find-replace`](#find-replace) (implemented)
- [`lorem-ipsum`](#lorem-ipsum) (implemented)
- [`markdown-to-html`](#markdown-to-html) (implemented)
- [`text-diff`](#text-diff) (implemented)
- [`bold-text-generator`](#bold-text-generator) (stub)
- [`bubble-text`](#bubble-text) (stub)
- [`cursive-text-generator`](#cursive-text-generator) (stub)
- [`decrypt-text`](#decrypt-text) (stub)
- [`duplicate-word-finder`](#duplicate-word-finder) (stub)
- [`encrypt-text`](#encrypt-text) (stub)
- [`extract-emails`](#extract-emails) (stub)
- [`extract-hashtags`](#extract-hashtags) (stub)
- [`extract-mentions`](#extract-mentions) (stub)
- [`extract-numbers`](#extract-numbers) (stub)
- [`extract-phone-numbers`](#extract-phone-numbers) (stub)
- [`extract-urls`](#extract-urls) (stub)
- [`fancy-text-generator`](#fancy-text-generator) (stub)
- [`fancy-to-plain-text`](#fancy-to-plain-text) (stub)
- [`html-to-markdown`](#html-to-markdown) (stub)
- [`italic-text-generator`](#italic-text-generator) (stub)
- [`line-counter`](#line-counter) (stub)
- [`line-numbers`](#line-numbers) (stub)
- [`markdown-diff`](#markdown-diff) (stub)
- [`markdown-editor`](#markdown-editor) (stub)
- [`markdown-formatter`](#markdown-formatter) (stub)
- [`markdown-link-extractor`](#markdown-link-extractor) (stub)
- [`markdown-preview`](#markdown-preview) (stub)
- [`markdown-toc`](#markdown-toc) (stub)
- [`paragraph-counter`](#paragraph-counter) (stub)
- [`reading-time`](#reading-time) (stub)
- [`remove-duplicate-lines`](#remove-duplicate-lines) (stub)
- [`remove-empty-lines`](#remove-empty-lines) (stub)
- [`remove-extra-spaces`](#remove-extra-spaces) (stub)
- [`repeated-phrase-finder`](#repeated-phrase-finder) (stub)
- [`reverse-lines`](#reverse-lines) (stub)
- [`sentence-counter`](#sentence-counter) (stub)
- [`shuffle-lines`](#shuffle-lines) (stub)
- [`small-caps-text`](#small-caps-text) (stub)
- [`smart-quotes`](#smart-quotes) (stub)
- [`sort-lines`](#sort-lines) (stub)
- [`strikethrough-text`](#strikethrough-text) (stub)
- [`strip-html-tags`](#strip-html-tags) (stub)
- [`text-analyzer`](#text-analyzer) (stub)
- [`text-cleaner`](#text-cleaner) (stub)
- [`text-redactor`](#text-redactor) (stub)
- [`trim-whitespace`](#trim-whitespace) (stub)
- [`upside-down-text`](#upside-down-text) (stub)
- [`word-counter`](#word-counter) (stub)

## `case-converter`

**Case Converter** (implemented)

UPPER, lower, Title, Sentence and code cases.

```bash
vu run case-converter --case camel "hello_world"
```

## `character-counter`

**Character Counter** (implemented)

Characters with and without spaces, bytes.

```bash
vu run character-counter "hello world"
```

## `find-replace`

**Find & Replace** (implemented)

Replace text with plain or regex search.

```bash
vu run find-replace --find foo --replace bar "foo bar"
```

## `lorem-ipsum`

**Lorem Ipsum** (implemented)

Placeholder paragraphs, sentences or words.

```bash
vu run lorem-ipsum --count 2
```

## `markdown-to-html`

**Markdown to HTML** (implemented)

Convert Markdown to clean, sanitized HTML.

```bash
vu run markdown-to-html "# Hello"
```

## `text-diff`

**Text Diff** (implemented)

Compare two versions of any text.

```bash
vu run text-diff "one line" "two line"
```

## `bold-text-generator`

**Bold Text Generator** (stub)

𝐁𝐨𝐥𝐝 Unicode text for posts and bios.

```bash
vu --json run bold-text-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `bubble-text`

**Bubble Text** (stub)

Ⓒⓘⓡⓒⓛⓔⓓ and squared letters.

```bash
vu --json run bubble-text
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `cursive-text-generator`

**Cursive Text Generator** (stub)

𝒮𝒸𝓇𝒾𝓅𝓉 and cursive Unicode letters.

```bash
vu --json run cursive-text-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `decrypt-text`

**Decrypt Text** (stub)

Read a message encrypted with Encrypt Text.

```bash
vu --json run decrypt-text
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `duplicate-word-finder`

**Duplicate Word Finder** (stub)

Overused words and accidental doubles like “the the”.

```bash
vu --json run duplicate-word-finder
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `encrypt-text`

**Encrypt Text** (stub)

Turn a message into password-protected Base64.

```bash
vu --json run encrypt-text
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `extract-emails`

**Extract Emails** (stub)

Find every email address.

```bash
vu --json run extract-emails
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `extract-hashtags`

**Extract Hashtags** (stub)

Collect #hashtags from posts.

```bash
vu --json run extract-hashtags
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `extract-mentions`

**Extract Mentions** (stub)

Collect @mentions from posts.

```bash
vu --json run extract-mentions
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `extract-numbers`

**Extract Numbers** (stub)

Pull every number out of text.

```bash
vu --json run extract-numbers
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `extract-phone-numbers`

**Extract Phone Numbers** (stub)

Find phone numbers in text.

```bash
vu --json run extract-phone-numbers
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `extract-urls`

**Extract URLs** (stub)

Pull every link out of text.

```bash
vu --json run extract-urls
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `fancy-text-generator`

**Fancy Text Generator** (stub)

30 Unicode styles: bold, script, bubbles, upside-down, that paste anywhere.

```bash
vu --json run fancy-text-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `fancy-to-plain-text`

**Fancy Text to Plain Text** (stub)

Turn Unicode-styled text back into normal letters.

```bash
vu --json run fancy-to-plain-text
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `html-to-markdown`

**HTML to Markdown** (stub)

Convert HTML (sanitized first) into Markdown.

```bash
vu --json run html-to-markdown
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `italic-text-generator`

**Italic Text Generator** (stub)

𝘐𝘵𝘢𝘭𝘪𝘤 Unicode text that pastes anywhere.

```bash
vu --json run italic-text-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `line-counter`

**Line Counter** (stub)

Lines, blank lines and the longest line.

```bash
vu --json run line-counter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `line-numbers`

**Line Numbers** (stub)

Add or remove line numbers.

```bash
vu --json run line-numbers
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `markdown-diff`

**Markdown Diff** (stub)

Compare two Markdown documents line by line.

```bash
vu --json run markdown-diff
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `markdown-editor`

**Markdown Editor** (stub)

Write Markdown with a live, sanitized preview.

```bash
vu --json run markdown-editor
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `markdown-formatter`

**Markdown Formatter** (stub)

Consistent headings, bullets and spacing.

```bash
vu --json run markdown-formatter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `markdown-link-extractor`

**Markdown Link Extractor** (stub)

Every link, image and reference in a Markdown file.

```bash
vu --json run markdown-link-extractor
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `markdown-preview`

**Markdown Preview** (stub)

Render a Markdown file full-width.

```bash
vu --json run markdown-preview
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `markdown-toc`

**Markdown TOC Generator** (stub)

Table of contents with GitHub-style anchors.

```bash
vu --json run markdown-toc
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `paragraph-counter`

**Paragraph Counter** (stub)

How many paragraphs, words per paragraph.

```bash
vu --json run paragraph-counter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `reading-time`

**Reading Time** (stub)

Estimate reading and speaking time.

```bash
vu --json run reading-time
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `remove-duplicate-lines`

**Remove Duplicate Lines** (stub)

Keep the first of every repeated line.

```bash
vu --json run remove-duplicate-lines
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `remove-empty-lines`

**Remove Empty Lines** (stub)

Delete blank lines.

```bash
vu --json run remove-empty-lines
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `remove-extra-spaces`

**Remove Extra Spaces** (stub)

Collapse runs of spaces into one.

```bash
vu --json run remove-extra-spaces
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `repeated-phrase-finder`

**Repeated Phrase Finder** (stub)

Phrases you used more than once.

```bash
vu --json run repeated-phrase-finder
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `reverse-lines`

**Reverse Lines** (stub)

Flip the order of lines.

```bash
vu --json run reverse-lines
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `sentence-counter`

**Sentence Counter** (stub)

Sentences, average length and readability.

```bash
vu --json run sentence-counter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `shuffle-lines`

**Shuffle Lines** (stub)

Randomize the order of lines.

```bash
vu --json run shuffle-lines
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `small-caps-text`

**Small Caps Text** (stub)

sᴍᴀʟʟ ᴄᴀᴘs Unicode text.

```bash
vu --json run small-caps-text
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `smart-quotes`

**Smart Quotes to Straight** (stub)

Replace curly quotes and apostrophes with straight ones.

```bash
vu --json run smart-quotes
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `sort-lines`

**Sort Lines** (stub)

Alphabetical, natural or by length.

```bash
vu --json run sort-lines
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `strikethrough-text`

**Strikethrough Text** (stub)

S̶t̶r̶i̶k̶e̶ through text with combining marks.

```bash
vu --json run strikethrough-text
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `strip-html-tags`

**Strip HTML Tags** (stub)

Plain text from HTML markup.

```bash
vu --json run strip-html-tags
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `text-analyzer`

**Text Analyzer** (stub)

Words, sentences, paragraphs, reading time.

```bash
vu --json run text-analyzer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `text-cleaner`

**Text Cleaner** (stub)

Trim, dedupe, sort and clean up messy text.

```bash
vu --json run text-cleaner
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `text-redactor`

**Text Redactor** (stub)

Black out emails, phone numbers, cards and names.

```bash
vu --json run text-redactor
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `trim-whitespace`

**Trim Whitespace** (stub)

Remove spaces at the start and end of every line.

```bash
vu --json run trim-whitespace
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `upside-down-text`

**Upside Down Text** (stub)

Flip text upside down (ʇxǝʇ uʍop ǝpısdn).

```bash
vu --json run upside-down-text
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `word-counter`

**Word Counter** (stub)

Count words as you type or paste.

```bash
vu --json run word-counter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.
