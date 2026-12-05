# Security

Password, PIN, and token helpers that run locally.

3 tools.

## Contents

- [`passphrase-generator`](#passphrase-generator)
- [`password-generator`](#password-generator)
- [`pin-generator`](#pin-generator)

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
