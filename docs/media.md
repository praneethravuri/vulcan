# Media

Generate simple audio and GIF output without ffmpeg. WAV input tools accept 16-bit mono PCM. Joining requires a common sample rate.

13 tools.

## Contents

- [`audio-fade`](#audio-fade)
- [`audio-inspector`](#audio-inspector)
- [`audio-joiner`](#audio-joiner)
- [`audio-speed`](#audio-speed)
- [`audio-trimmer`](#audio-trimmer)
- [`audio-volume`](#audio-volume)
- [`audio-waveform`](#audio-waveform)
- [`dtmf-generator`](#dtmf-generator)
- [`frequency-sweep`](#frequency-sweep)
- [`noise-generator`](#noise-generator)
- [`normalize-audio`](#normalize-audio)
- [`reverse-audio`](#reverse-audio)
- [`tone-generator`](#tone-generator)

## `audio-fade`

**Audio Fade In / Out**

Add smooth fades to a clip.

```bash
vu run audio-fade
```

## `audio-inspector`

**Audio Inspector**

Format, duration, sample rate, tags and waveform.

```bash
vu run audio-inspector
```

## `audio-joiner`

**Audio Joiner**

Merge several audio files into one, with gaps or crossfades.

```bash
vu run audio-joiner
```

## `audio-speed`

**Change Audio Speed**

Speed up or slow down audio (pitch follows, like a tape).

```bash
vu run audio-speed
```

## `audio-trimmer`

**Audio Trimmer**

Cut a section of audio and save it as WAV.

```bash
vu run audio-trimmer
```

## `audio-volume`

**Change Audio Volume**

Make audio louder or quieter, with fades.

```bash
vu run audio-volume
```

## `audio-waveform`

**Waveform Viewer**

Render a waveform image for any audio file.

```bash
vu run audio-waveform
```

## `dtmf-generator`

**DTMF Tone Generator**

Telephone keypad tones for any number.

```bash
vu run dtmf-generator --seconds 0.1 --rate 8000 --out dtmf.wav "12#"
```

## `frequency-sweep`

**Frequency Sweep**

A tone gliding from low to high, test speakers and hearing.

```bash
vu run frequency-sweep
```

## `noise-generator`

**Noise Generator**

Generate white-noise WAV audio.

```bash
vu run noise-generator --seconds 0.5 --rate 44100 --out noise.wav
```

## `normalize-audio`

**Normalize Audio**

Raise the level so the loudest peak hits a target.

```bash
vu run normalize-audio
```

## `reverse-audio`

**Reverse Audio**

Play a recording backwards.

```bash
vu run reverse-audio
```

## `tone-generator`

**Tone Generator**

Generate a sine-wave WAV tone.

```bash
vu run tone-generator --freq 440 --seconds 0.5 --rate 44100 --out tone.wav
```
