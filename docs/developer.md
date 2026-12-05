# Developer

Encoding, hashing, URLs, and other developer utilities.

22 tools.

## Contents

- [`base64`](#base64)
- [`base64-decode`](#base64-decode)
- [`chmod-calculator`](#chmod-calculator)
- [`file-hash`](#file-hash)
- [`hash-generator`](#hash-generator)
- [`html-entities`](#html-entities)
- [`http-status`](#http-status)
- [`jwt-decoder`](#jwt-decoder)
- [`lowercase`](#lowercase)
- [`mime-lookup`](#mime-lookup)
- [`random-string`](#random-string)
- [`regex-tester`](#regex-tester)
- [`subnet-calculator`](#subnet-calculator)
- [`timestamp-converter`](#timestamp-converter)
- [`unix-timestamp`](#unix-timestamp)
- [`uppercase`](#uppercase)
- [`url-decoder`](#url-decoder)
- [`url-encoder`](#url-encoder)
- [`url-parser`](#url-parser)
- [`user-agent`](#user-agent)
- [`uuid-generator`](#uuid-generator)
- [`xml-formatter`](#xml-formatter)

## `base64`

**Base64 Encoder**

Encode text or files as Base64 and data URLs.

```bash
vu run base64 "hi"
```

## `base64-decode`

**Base64 Decoder**

Decode Base64 back to text or a file.

```bash
vu run base64-decode "aGk="
```

## `chmod-calculator`

**chmod Calculator**

Unix permissions: checkboxes, octal, symbolic and umask.

```bash
vu run chmod-calculator 755
```

## `file-hash`

**File Hash / Checksum**

SHA-256, SHA-384, SHA-512 and SHA-1 of any file, verify downloads.

```bash
vu run file-hash --in README.md --algo sha256
```

## `hash-generator`

**Hash Generator**

SHA-1, SHA-256, SHA-384, SHA-512 and HMAC.

```bash
vu run hash-generator --algo sha256 "abc"
```

## `html-entities`

**HTML Encoder**

Escape text as HTML entities.

```bash
vu run html-entities --mode encode "<a>"
```

## `http-status`

**HTTP Status Codes**

Every status code with meaning and usage.

```bash
vu run http-status 404
```

## `jwt-decoder`

**JWT Decoder**

Decode header and claims, verify HMAC signatures.

```bash
vu run jwt-decoder "eyJhbGciOiJub25lIn0.eyJzdWIiOiIxIn0."
```

## `lowercase`

**lowercase**

Convert text to lowercase.

```bash
vu run lowercase "ABC"
```

## `mime-lookup`

**MIME Type Lookup**

Find the MIME type for an extension, or the reverse.

```bash
vu run mime-lookup .png
```

## `random-string`

**Random String Generator**

Random strings from any character set.

```bash
vu run random-string --length 16 --charset hex
```

## `regex-tester`

**Regex Tester**

Live matching, capture groups and replace.

```bash
vu run regex-tester --pattern "[0-9]+" "abc123"
```

## `subnet-calculator`

**Subnet / CIDR Calculator**

Network, broadcast, host range and mask for any IPv4 CIDR.

```bash
vu run subnet-calculator 10.0.0.5/24
```

## `timestamp-converter`

**Timestamp Converter**

Unix time, ISO 8601 and time zones.

```bash
vu run timestamp-converter 1700000000
```

## `unix-timestamp`

**Unix Timestamp**

Current epoch time and conversions.

```bash
vu run unix-timestamp
```

## `uppercase`

**UPPERCASE**

Convert text to UPPERCASE.

```bash
vu run uppercase "abc"
```

## `url-decoder`

**URL Decoder**

Decode percent-encoded URLs and parameters.

```bash
vu run url-decoder "a%20b"
```

## `url-encoder`

**URL Encoder**

Percent-encode text and parse query strings.

```bash
vu run url-encoder "a b"
```

## `url-parser`

**URL Parser**

Break a URL into protocol, host, path, query and fragment.

```bash
vu run url-parser "https://example.com/path?q=1#f"
```

## `user-agent`

**User-Agent Inspector**

Parse browser, engine, OS and device from a UA string.

```bash
vu run user-agent "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"
```

## `uuid-generator`

**UUID Generator**

Generate UUID v4 and time-ordered v7 IDs.

```bash
vu run uuid-generator --count 1
```

## `xml-formatter`

**XML Formatter**

Pretty-print, minify and validate XML.

```bash
printf '%s' '<root><a/></root>' | vu run xml-formatter
```
