# Security

Password, PIN, and token helpers that run locally.

8 tools in the catalog. 3 implemented.

Implemented tools are listed first.

## Contents

- [`passphrase-generator`](#passphrase-generator) (implemented)
- [`password-generator`](#password-generator) (implemented)
- [`pin-generator`](#pin-generator) (implemented)
- [`exif-remover`](#exif-remover) (stub)
- [`exif-viewer`](#exif-viewer) (stub)
- [`jwt-inspect`](#jwt-inspect) (stub)
- [`random-base64`](#random-base64) (stub)
- [`random-hex`](#random-hex) (stub)

## `passphrase-generator`

**Passphrase Generator** (implemented)

Memorable multi-word passphrases.

```bash
vu run passphrase-generator --count 4
```

## `password-generator`

**Password Generator** (implemented)

Strong random passwords with entropy estimate.

```bash
vu run password-generator --length 24 --charset ascii
```

## `pin-generator`

**PIN Generator** (implemented)

Random numeric PINs.

```bash
vu run pin-generator --length 4
```

## `exif-remover`

**EXIF Remover** (stub)

Remove location and camera data from photos.

```bash
vu --json run exif-remover
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `exif-viewer`

**EXIF Viewer** (stub)

See exactly what your photos reveal.

```bash
vu --json run exif-viewer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `jwt-inspect`

**Token Inspector** (stub)

Check a JWT’s claims and expiry before using it.

```bash
vu --json run jwt-inspect
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `random-base64`

**Random Base64 / Key Generator** (stub)

Secure random bytes as hex, Base64 and Base64URL.

```bash
vu --json run random-base64
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `random-hex`

**Random Hex Generator** (stub)

Secure random hexadecimal strings.

```bash
vu --json run random-hex
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.
