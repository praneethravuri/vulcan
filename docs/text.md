# Text

Transform and analyze plain text.

6 tools.

## Contents

- [`case-converter`](#case-converter)
- [`character-counter`](#character-counter)
- [`find-replace`](#find-replace)
- [`lorem-ipsum`](#lorem-ipsum)
- [`markdown-to-html`](#markdown-to-html)
- [`text-diff`](#text-diff)

## `case-converter`

**Case Converter**

UPPER, lower, Title, Sentence and code cases.

```bash
vu run case-converter --case camel "hello_world"
```

## `character-counter`

**Character Counter**

Characters with and without spaces, bytes.

```bash
vu run character-counter "hello world"
```

## `find-replace`

**Find & Replace**

Replace text with plain or regex search.

```bash
vu run find-replace --find foo --replace bar "foo bar"
```

## `lorem-ipsum`

**Lorem Ipsum**

Placeholder paragraphs, sentences or words.

```bash
vu run lorem-ipsum --count 2
```

## `markdown-to-html`

**Markdown to HTML**

Convert Markdown to clean, sanitized HTML.

```bash
vu run markdown-to-html "# Hello"
```

## `text-diff`

**Text Diff**

Compare two versions of any text.

```bash
vu run text-diff "one line" "two line"
```
