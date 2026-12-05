# Developer

Encoding, hashing, URLs, and other developer utilities.

109 tools in the catalog. 22 implemented.

Implemented tools are listed first.

## Contents

- [`base64`](#base64) (implemented)
- [`base64-decode`](#base64-decode) (implemented)
- [`chmod-calculator`](#chmod-calculator) (implemented)
- [`file-hash`](#file-hash) (implemented)
- [`hash-generator`](#hash-generator) (implemented)
- [`html-entities`](#html-entities) (implemented)
- [`http-status`](#http-status) (implemented)
- [`jwt-decoder`](#jwt-decoder) (implemented)
- [`lowercase`](#lowercase) (implemented)
- [`mime-lookup`](#mime-lookup) (implemented)
- [`random-string`](#random-string) (implemented)
- [`regex-tester`](#regex-tester) (implemented)
- [`subnet-calculator`](#subnet-calculator) (implemented)
- [`timestamp-converter`](#timestamp-converter) (implemented)
- [`unix-timestamp`](#unix-timestamp) (implemented)
- [`uppercase`](#uppercase) (implemented)
- [`url-decoder`](#url-decoder) (implemented)
- [`url-encoder`](#url-encoder) (implemented)
- [`url-parser`](#url-parser) (implemented)
- [`user-agent`](#user-agent) (implemented)
- [`uuid-generator`](#uuid-generator) (implemented)
- [`xml-formatter`](#xml-formatter) (implemented)
- [`ascii-converter`](#ascii-converter) (stub)
- [`ascii-table`](#ascii-table) (stub)
- [`axios-generator`](#axios-generator) (stub)
- [`base32-encoder`](#base32-encoder) (stub)
- [`binary-converter`](#binary-converter) (stub)
- [`browser-info`](#browser-info) (stub)
- [`camel-case`](#camel-case) (stub)
- [`cidr-splitter`](#cidr-splitter) (stub)
- [`clamp-generator`](#clamp-generator) (stub)
- [`code-point-converter`](#code-point-converter) (stub)
- [`code-to-image`](#code-to-image) (stub)
- [`color-tools`](#color-tools) (stub)
- [`constant-case`](#constant-case) (stub)
- [`contrast-checker`](#contrast-checker) (stub)
- [`conventional-commit`](#conventional-commit) (stub)
- [`cron-helper`](#cron-helper) (stub)
- [`css-formatter`](#css-formatter) (stub)
- [`css-minifier`](#css-minifier) (stub)
- [`css-playground`](#css-playground) (stub)
- [`curl-converter`](#curl-converter) (stub)
- [`curl-generator`](#curl-generator) (stub)
- [`diff-checker`](#diff-checker) (stub)
- [`dot-case`](#dot-case) (stub)
- [`fetch-generator`](#fetch-generator) (stub)
- [`git-branch-name`](#git-branch-name) (stub)
- [`git-commands`](#git-commands) (stub)
- [`github-url-parser`](#github-url-parser) (stub)
- [`gitignore-generator`](#gitignore-generator) (stub)
- [`golden-ratio`](#golden-ratio) (stub)
- [`grid-calculator`](#grid-calculator) (stub)
- [`hex-decoder`](#hex-decoder) (stub)
- [`hex-encoder`](#hex-encoder) (stub)
- [`hex-viewer`](#hex-viewer) (stub)
- [`html-decode`](#html-decode) (stub)
- [`html-formatter`](#html-formatter) (stub)
- [`html-minifier`](#html-minifier) (stub)
- [`html-playground`](#html-playground) (stub)
- [`http-client`](#http-client) (stub)
- [`http-headers-reference`](#http-headers-reference) (stub)
- [`httpie-generator`](#httpie-generator) (stub)
- [`ip-converter`](#ip-converter) (stub)
- [`ip-range-to-cidr`](#ip-range-to-cidr) (stub)
- [`ipv6-calculator`](#ipv6-calculator) (stub)
- [`javascript-playground`](#javascript-playground) (stub)
- [`jwt-generator`](#jwt-generator) (stub)
- [`kebab-case`](#kebab-case) (stub)
- [`key-pair-generator`](#key-pair-generator) (stub)
- [`keyboard-tester`](#keyboard-tester) (stub)
- [`mock-json`](#mock-json) (stub)
- [`morse-code`](#morse-code) (stub)
- [`nanoid-generator`](#nanoid-generator) (stub)
- [`number-base-converter`](#number-base-converter) (stub)
- [`octal-converter`](#octal-converter) (stub)
- [`og-image-maker`](#og-image-maker) (stub)
- [`pascal-case`](#pascal-case) (stub)
- [`path-case`](#path-case) (stub)
- [`px-to-rem`](#px-to-rem) (stub)
- [`query-string-builder`](#query-string-builder) (stub)
- [`query-string-parser`](#query-string-parser) (stub)
- [`regex-escape`](#regex-escape) (stub)
- [`regex-library`](#regex-library) (stub)
- [`regex-match-extractor`](#regex-match-extractor) (stub)
- [`regex-splitter`](#regex-splitter) (stub)
- [`rot13`](#rot13) (stub)
- [`rsa-key-generator`](#rsa-key-generator) (stub)
- [`secret-generator`](#secret-generator) (stub)
- [`semver-calculator`](#semver-calculator) (stub)
- [`semver-parser`](#semver-parser) (stub)
- [`sentence-case`](#sentence-case) (stub)
- [`slug-generator`](#slug-generator) (stub)
- [`snake-case`](#snake-case) (stub)
- [`sql-formatter`](#sql-formatter) (stub)
- [`sql-in-clause`](#sql-in-clause) (stub)
- [`sql-insert-generator`](#sql-insert-generator) (stub)
- [`sql-minifier`](#sql-minifier) (stub)
- [`ssh-key-generator`](#ssh-key-generator) (stub)
- [`title-case`](#title-case) (stub)
- [`totp-generator`](#totp-generator) (stub)
- [`unicode-converter`](#unicode-converter) (stub)
- [`unicode-inspector`](#unicode-inspector) (stub)
- [`url-cleaner`](#url-cleaner) (stub)
- [`utm-builder`](#utm-builder) (stub)
- [`utm-cleaner`](#utm-cleaner) (stub)
- [`viewport-calculator`](#viewport-calculator) (stub)
- [`whitespace-visualizer`](#whitespace-visualizer) (stub)
- [`xml-validator`](#xml-validator) (stub)
- [`yaml-formatter`](#yaml-formatter) (stub)

## `base64`

**Base64 Encoder** (implemented)

Encode text or files as Base64 and data URLs.

```bash
vu run base64 "hi"
```

## `base64-decode`

**Base64 Decoder** (implemented)

Decode Base64 back to text or a file.

```bash
vu run base64-decode "aGk="
```

## `chmod-calculator`

**chmod Calculator** (implemented)

Unix permissions: checkboxes, octal, symbolic and umask.

```bash
vu run chmod-calculator 755
```

## `file-hash`

**File Hash / Checksum** (implemented)

SHA-256, SHA-384, SHA-512 and SHA-1 of any file, verify downloads.

```bash
vu run file-hash --in README.md --algo sha256
```

## `hash-generator`

**Hash Generator** (implemented)

SHA-1, SHA-256, SHA-384, SHA-512 and HMAC.

```bash
vu run hash-generator --algo sha256 "abc"
```

## `html-entities`

**HTML Encoder** (implemented)

Escape text as HTML entities.

```bash
vu run html-entities --mode encode "<a>"
```

## `http-status`

**HTTP Status Codes** (implemented)

Every status code with meaning and usage.

```bash
vu run http-status 404
```

## `jwt-decoder`

**JWT Decoder** (implemented)

Decode header and claims, verify HMAC signatures.

```bash
vu run jwt-decoder "eyJhbGciOiJub25lIn0.eyJzdWIiOiIxIn0."
```

## `lowercase`

**lowercase** (implemented)

Convert text to lowercase.

```bash
vu run lowercase "ABC"
```

## `mime-lookup`

**MIME Type Lookup** (implemented)

Find the MIME type for an extension, or the reverse.

```bash
vu run mime-lookup .png
```

## `random-string`

**Random String Generator** (implemented)

Random strings from any character set.

```bash
vu run random-string --length 16 --charset hex
```

## `regex-tester`

**Regex Tester** (implemented)

Live matching, capture groups and replace.

```bash
vu run regex-tester --pattern "[0-9]+" "abc123"
```

## `subnet-calculator`

**Subnet / CIDR Calculator** (implemented)

Network, broadcast, host range and mask for any IPv4 CIDR.

```bash
vu run subnet-calculator 10.0.0.5/24
```

## `timestamp-converter`

**Timestamp Converter** (implemented)

Unix time, ISO 8601 and time zones.

```bash
vu run timestamp-converter 1700000000
```

## `unix-timestamp`

**Unix Timestamp** (implemented)

Current epoch time and conversions.

```bash
vu run unix-timestamp
```

## `uppercase`

**UPPERCASE** (implemented)

Convert text to UPPERCASE.

```bash
vu run uppercase "abc"
```

## `url-decoder`

**URL Decoder** (implemented)

Decode percent-encoded URLs and parameters.

```bash
vu run url-decoder "a%20b"
```

## `url-encoder`

**URL Encoder** (implemented)

Percent-encode text and parse query strings.

```bash
vu run url-encoder "a b"
```

## `url-parser`

**URL Parser** (implemented)

Break a URL into protocol, host, path, query and fragment.

```bash
vu run url-parser "https://example.com/path?q=1#f"
```

## `user-agent`

**User-Agent Inspector** (implemented)

Parse browser, engine, OS and device from a UA string.

```bash
vu run user-agent "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"
```

## `uuid-generator`

**UUID Generator** (implemented)

Generate UUID v4 and time-ordered v7 IDs.

```bash
vu run uuid-generator --count 1
```

## `xml-formatter`

**XML Formatter** (implemented)

Pretty-print, minify and validate XML.

```bash
printf '%s' '<root><a/></root>' | vu run xml-formatter
```

## `ascii-converter`

**Text ⇄ ASCII Codes** (stub)

Characters to decimal byte values and back.

```bash
vu --json run ascii-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `ascii-table`

**ASCII Table** (stub)

All 128 ASCII characters with decimal, hex, octal and binary.

```bash
vu --json run ascii-table
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `axios-generator`

**Axios Code Generator** (stub)

Axios request code for any request.

```bash
vu --json run axios-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `base32-encoder`

**Base32 Encode / Decode** (stub)

RFC 4648 Base32 (used by TOTP secrets).

```bash
vu --json run base32-encoder
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `binary-converter`

**Text ⇄ Binary** (stub)

Text to 8-bit binary and back.

```bash
vu --json run binary-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `browser-info`

**Browser Info** (stub)

Screen, features and capabilities of this browser.

```bash
vu --json run browser-info
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `camel-case`

**camelCase** (stub)

Convert text to camelCase.

```bash
vu --json run camel-case
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `cidr-splitter`

**Subnet Splitter** (stub)

Divide a network into equal smaller subnets.

```bash
vu --json run cidr-splitter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `clamp-generator`

**CSS clamp() Generator** (stub)

Fluid font sizes and spacing between two viewport widths.

```bash
vu --json run clamp-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `code-point-converter`

**Text ⇄ Unicode Code Points** (stub)

U+0041 notation for every character.

```bash
vu --json run code-point-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `code-to-image`

**Code to Image** (stub)

Beautiful highlighted code screenshots for slides and posts.

```bash
vu --json run code-to-image
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `color-tools`

**Color Picker** (stub)

Pick and convert HEX, RGB, HSL, HSV and OKLCH.

```bash
vu --json run color-tools
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `constant-case`

**CONSTANT_CASE** (stub)

Convert text to CONSTANT_CASE.

```bash
vu --json run constant-case
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `contrast-checker`

**Contrast Checker** (stub)

WCAG 2 contrast ratio for text and UI.

```bash
vu --json run contrast-checker
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `conventional-commit`

**Conventional Commit Builder** (stub)

Well-formed commit messages with type, scope and breaking changes.

```bash
vu --json run conventional-commit
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `cron-helper`

**Cron Expression Helper** (stub)

Explain cron schedules and preview next runs.

```bash
vu --json run cron-helper
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `css-formatter`

**CSS Formatter** (stub)

Beautify CSS rules and media queries.

```bash
vu --json run css-formatter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `css-minifier`

**CSS Minifier** (stub)

Smaller CSS with strings and comments handled safely.

```bash
vu --json run css-minifier
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `css-playground`

**CSS Playground** (stub)

Try CSS against live HTML.

```bash
vu --json run css-playground
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `curl-converter`

**cURL Converter** (stub)

Turn a cURL command into fetch, Axios, Python, Go or PHP.

```bash
vu --json run curl-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `curl-generator`

**cURL Generator** (stub)

Build a cURL command from a request form.

```bash
vu --json run curl-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `diff-checker`

**Diff Checker** (stub)

Compare text, JSON or code side by side.

```bash
vu --json run diff-checker
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `dot-case`

**dot.case** (stub)

Convert text to dot.case.

```bash
vu --json run dot-case
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `fetch-generator`

**fetch() Code Generator** (stub)

JavaScript fetch code for any request.

```bash
vu --json run fetch-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `git-branch-name`

**Git Branch Name Generator** (stub)

Clean branch names from a ticket and description.

```bash
vu --json run git-branch-name
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `git-commands`

**Git Command Reference** (stub)

Everyday git commands, with undo recipes.

```bash
vu --json run git-commands
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `github-url-parser`

**GitHub URL Parser** (stub)

Owner, repo, branch and path, plus raw, clone and ZIP links.

```bash
vu --json run github-url-parser
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `gitignore-generator`

**Gitignore Generator** (stub)

Combine templates for Node, Python, Go, Rust, Next.js, IDEs and OSes.

```bash
vu --json run gitignore-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `golden-ratio`

**Golden Ratio Calculator** (stub)

Split a size by φ and build a golden type scale.

```bash
vu --json run golden-ratio
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `grid-calculator`

**8px Grid Calculator** (stub)

Snap sizes to an 8-point (or any) grid.

```bash
vu --json run grid-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `hex-decoder`

**Hex Decoder** (stub)

Hexadecimal bytes back to text.

```bash
vu --json run hex-decoder
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `hex-encoder`

**Hex Encoder** (stub)

Text to hexadecimal UTF-8 bytes.

```bash
vu --json run hex-encoder
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `hex-viewer`

**Hex Viewer** (stub)

Raw bytes of any file in hex and ASCII, with search and an inspector.

```bash
vu --json run hex-viewer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `html-decode`

**HTML Decoder** (stub)

Turn & and ' back into characters.

```bash
vu --json run html-decode
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `html-formatter`

**HTML Formatter** (stub)

Beautify HTML with consistent indentation.

```bash
vu --json run html-formatter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `html-minifier`

**HTML Minifier** (stub)

Remove whitespace and comments from HTML.

```bash
vu --json run html-minifier
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `html-playground`

**HTML / CSS / JS Playground** (stub)

Write code and see it run in a locked-down sandbox.

```bash
vu --json run html-playground
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `http-client`

**HTTP Client** (stub)

Send GET, POST, PUT, PATCH and DELETE requests from your browser.

```bash
vu --json run http-client
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `http-headers-reference`

**HTTP Headers Reference** (stub)

What every common request and response header does.

```bash
vu --json run http-headers-reference
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `httpie-generator`

**HTTPie Command Generator** (stub)

HTTPie commands for any request.

```bash
vu --json run httpie-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `ip-converter`

**IP Address Converter** (stub)

IPv4 as integer, hex, binary and IPv4-mapped IPv6.

```bash
vu --json run ip-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `ip-range-to-cidr`

**IP Range to CIDR** (stub)

The smallest set of CIDR blocks covering a range.

```bash
vu --json run ip-range-to-cidr
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `ipv6-calculator`

**IPv6 Calculator** (stub)

Compress, expand and analyse IPv6 addresses and prefixes.

```bash
vu --json run ipv6-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `javascript-playground`

**JavaScript Playground** (stub)

Run JavaScript with a console, no network access.

```bash
vu --json run javascript-playground
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `jwt-generator`

**JWT Generator / Signer** (stub)

Sign JWTs with HS256, RS256, PS256, ES256 or EdDSA.

```bash
vu --json run jwt-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `kebab-case`

**kebab-case** (stub)

Convert text to kebab-case.

```bash
vu --json run kebab-case
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `key-pair-generator`

**Key Pair Generator** (stub)

Ed25519, RSA and ECDSA keys as OpenSSH, PEM and JWK.

```bash
vu --json run key-pair-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `keyboard-tester`

**Keyboard Inspector** (stub)

See key, code and modifiers for any keypress, plus app shortcuts.

```bash
vu --json run keyboard-tester
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `mock-json`

**Mock JSON Generator** (stub)

Synthetic JSON records from a schema.

```bash
vu --json run mock-json
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `morse-code`

**Morse Code Translator** (stub)

Text ⇄ Morse code.

```bash
vu --json run morse-code
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `nanoid-generator`

**Nano ID Generator** (stub)

Short, URL-safe random IDs with custom alphabets.

```bash
vu --json run nanoid-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `number-base-converter`

**Number Base Converter** (stub)

Binary, octal, decimal, hex and any base 2–36, any size.

```bash
vu --json run number-base-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `octal-converter`

**Text ⇄ Octal** (stub)

Characters to octal byte values.

```bash
vu --json run octal-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `og-image-maker`

**Open Graph Image (1200×630)** (stub)

Link-preview images for websites and blogs.

```bash
vu --json run og-image-maker
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pascal-case`

**PascalCase** (stub)

Convert text to PascalCase.

```bash
vu --json run pascal-case
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `path-case`

**path/case** (stub)

Convert text to path/case.

```bash
vu --json run path-case
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `px-to-rem`

**px ⇄ rem / em Converter** (stub)

Pixels to rem and em (and back) for any root size.

```bash
vu --json run px-to-rem
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `query-string-builder`

**Query String Builder** (stub)

Build properly encoded ?key=value strings.

```bash
vu --json run query-string-builder
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `query-string-parser`

**Query String Parser** (stub)

See every parameter in a URL, decoded.

```bash
vu --json run query-string-parser
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `regex-escape`

**Regex Escape** (stub)

Escape special characters so text matches literally.

```bash
vu --json run regex-escape
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `regex-library`

**Regex Patterns** (stub)

Ready-made patterns for emails, URLs, dates and more.

```bash
vu --json run regex-library
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `regex-match-extractor`

**Regex Match Extractor** (stub)

Pull every match or capture group into a list.

```bash
vu --json run regex-match-extractor
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `regex-splitter`

**Regex Splitter** (stub)

Split text on a regular expression.

```bash
vu --json run regex-splitter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `rot13`

**ROT13** (stub)

The classic letter-rotation cipher.

```bash
vu --json run rot13
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `rsa-key-generator`

**RSA Key Generator** (stub)

2048–4096-bit RSA keys in PEM (SPKI / PKCS#8).

```bash
vu --json run rsa-key-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `secret-generator`

**Secret Key Generator** (stub)

256-bit keys as hex, Base64 or Base64URL.

```bash
vu --json run secret-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `semver-calculator`

**SemVer Calculator** (stub)

Parse, compare and bump versions; check npm ranges.

```bash
vu --json run semver-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `semver-parser`

**SemVer Parser** (stub)

Major, minor, patch, pre-release and build parts.

```bash
vu --json run semver-parser
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `sentence-case`

**Sentence case** (stub)

Convert text to Sentence case.

```bash
vu --json run sentence-case
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `slug-generator`

**Slug Generator** (stub)

Turn titles into clean URL slugs.

```bash
vu --json run slug-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `snake-case`

**snake_case** (stub)

Convert text to snake_case.

```bash
vu --json run snake-case
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `sql-formatter`

**SQL Formatter** (stub)

Format and highlight SQL for many dialects.

```bash
vu --json run sql-formatter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `sql-in-clause`

**SQL IN Clause Generator** (stub)

Turn a list of values into IN (…).

```bash
vu --json run sql-in-clause
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `sql-insert-generator`

**SQL INSERT Generator** (stub)

Batch INSERTs for PostgreSQL, MySQL, SQLite and SQL Server.

```bash
vu --json run sql-insert-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `sql-minifier`

**SQL Minifier** (stub)

Collapse SQL onto a single line.

```bash
vu --json run sql-minifier
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `ssh-key-generator`

**SSH Key Generator** (stub)

id_ed25519 / id_rsa key pairs ready for ~/.ssh and GitHub.

```bash
vu --json run ssh-key-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `title-case`

**Title Case** (stub)

Convert text to Title Case.

```bash
vu --json run title-case
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `totp-generator`

**2FA Code Generator (TOTP)** (stub)

Live authenticator codes from a secret or otpauth:// link, plus setup QR codes.

```bash
vu --json run totp-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `unicode-converter`

**Unicode Escape Converter** (stub)

Text ⇄ \u escapes, code points and back.

```bash
vu --json run unicode-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `unicode-inspector`

**Unicode Character Inspector** (stub)

Code point, UTF-8/16 bytes and type of every character.

```bash
vu --json run unicode-inspector
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `url-cleaner`

**URL Cleaner** (stub)

Strip utm_, fbclid, gclid and other tracking from links.

```bash
vu --json run url-cleaner
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `utm-builder`

**UTM Link Builder** (stub)

Campaign URLs with utm_source, medium and campaign.

```bash
vu --json run utm-builder
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `utm-cleaner`

**UTM Cleaner** (stub)

Remove UTM campaign parameters from a link.

```bash
vu --json run utm-cleaner
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `viewport-calculator`

**Viewport Unit Calculator** (stub)

vw, vh, vmin and vmax to pixels.

```bash
vu --json run viewport-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `whitespace-visualizer`

**Whitespace Visualizer** (stub)

Reveal tabs, NBSPs and invisible characters.

```bash
vu --json run whitespace-visualizer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `xml-validator`

**XML Validator** (stub)

Check that XML is well-formed.

```bash
vu --json run xml-validator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `yaml-formatter`

**YAML Formatter** (stub)

Validate and format YAML, convert to JSON.

```bash
vu --json run yaml-formatter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.
