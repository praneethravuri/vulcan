# Utilities

Everyday converters and calculators.

6 tools.

## Contents

- [`bytes-converter`](#bytes-converter)
- [`noise-generator`](#noise-generator)
- [`percentage-calculator`](#percentage-calculator)
- [`roman-numerals`](#roman-numerals)
- [`temperature-converter`](#temperature-converter)
- [`tone-generator`](#tone-generator)

## `bytes-converter`

**Bytes Converter**

Convert bytes units instantly.

```bash
vu run bytes-converter "1024"
```

## `noise-generator`

**White / Pink / Brown Noise**

Noise for focus, sleep or acoustic testing.

```bash
vu run noise-generator --seconds 0.5 --rate 44100 --out noise.wav
```

## `percentage-calculator`

**Percentage Calculator**

Percent of, what percent, change and difference.

```bash
vu run percentage-calculator --mode of --a 25 --b 200
```

## `roman-numerals`

**Roman Numeral Converter**

Numbers to Roman numerals and back (1–3999).

```bash
vu run roman-numerals --to roman 42
```

## `temperature-converter`

**Temperature Converter**

Convert temperature units instantly.

```bash
vu run temperature-converter --from C --to F 0
```

## `tone-generator`

**Tone Generator**

Sine, square, saw and triangle tones at any frequency.

```bash
vu run tone-generator --freq 440 --seconds 0.5 --rate 44100 --out tone.wav
```
