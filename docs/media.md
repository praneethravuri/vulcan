# Media

Generate simple audio and GIF output without ffmpeg.

2 tools.

## Contents

- [`dtmf-generator`](#dtmf-generator)
- [`gif-maker-media`](#gif-maker-media)

## `dtmf-generator`

**DTMF Tone Generator**

Telephone keypad tones for any number.

```bash
vu run dtmf-generator --seconds 0.1 --rate 8000 --out dtmf.wav "12#"
```

## `gif-maker-media`

**Images to GIF**

Turn a set of images into an animated GIF.

```bash
vu run gif-maker-media --delay 50 --out out.gif a.png b.png
```
