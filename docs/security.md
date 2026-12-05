# Security

Password, PIN, and token helpers that run locally.

8 tools.

## Contents

- [`exif-remover`](#exif-remover)
- [`exif-viewer`](#exif-viewer)
- [`jwt-inspect`](#jwt-inspect)
- [`passphrase-generator`](#passphrase-generator)
- [`password-generator`](#password-generator)
- [`pin-generator`](#pin-generator)
- [`random-base64`](#random-base64)
- [`random-hex`](#random-hex)

## `exif-remover`

**EXIF Remover**

Remove location and camera data from photos.

```bash
vu run exif-remover
```

## `exif-viewer`

**EXIF Viewer**

See exactly what your photos reveal.

```bash
vu run exif-viewer
```

## `jwt-inspect`

**Token Inspector**

Check a JWT’s claims and expiry before using it.

```bash
vu run jwt-inspect
```

## `passphrase-generator`

**Passphrase Generator**

Memorable multi-word passphrases.

```bash
vu run passphrase-generator --count 4
```

## `password-generator`

**Password Generator**

Strong random passwords with entropy estimate.

```bash
vu run password-generator --length 24 --charset ascii
```

## `pin-generator`

**PIN Generator**

Random numeric PINs.

```bash
vu run pin-generator --length 4
```

## `random-base64`

**Random Base64 / Key Generator**

Secure random bytes as hex, Base64 and Base64URL.

```bash
vu run random-base64
```

## `random-hex`

**Random Hex Generator**

Secure random hexadecimal strings.

```bash
vu run random-hex
```
