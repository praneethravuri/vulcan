# Media

Generate simple audio and GIF output without ffmpeg.

35 tools in the catalog. 2 implemented.

Implemented tools are listed first.

## Contents

- [`dtmf-generator`](#dtmf-generator) (implemented)
- [`gif-maker-media`](#gif-maker-media) (implemented)
- [`audio-converter`](#audio-converter) (stub)
- [`audio-fade`](#audio-fade) (stub)
- [`audio-inspector`](#audio-inspector) (stub)
- [`audio-joiner`](#audio-joiner) (stub)
- [`audio-pitch`](#audio-pitch) (stub)
- [`audio-spectrogram`](#audio-spectrogram) (stub)
- [`audio-speed`](#audio-speed) (stub)
- [`audio-tempo`](#audio-tempo) (stub)
- [`audio-trimmer`](#audio-trimmer) (stub)
- [`audio-volume`](#audio-volume) (stub)
- [`audio-waveform`](#audio-waveform) (stub)
- [`binaural-beats`](#binaural-beats) (stub)
- [`extract-audio`](#extract-audio) (stub)
- [`frequency-sweep`](#frequency-sweep) (stub)
- [`mute-video`](#mute-video) (stub)
- [`normalize-audio`](#normalize-audio) (stub)
- [`remove-silence`](#remove-silence) (stub)
- [`reverse-audio`](#reverse-audio) (stub)
- [`screen-recorder`](#screen-recorder) (stub)
- [`stereo-to-mono`](#stereo-to-mono) (stub)
- [`video-compress`](#video-compress) (stub)
- [`video-converter`](#video-converter) (stub)
- [`video-crop`](#video-crop) (stub)
- [`video-frames`](#video-frames) (stub)
- [`video-inspector`](#video-inspector) (stub)
- [`video-resize`](#video-resize) (stub)
- [`video-rotate`](#video-rotate) (stub)
- [`video-speed`](#video-speed) (stub)
- [`video-thumbnails`](#video-thumbnails) (stub)
- [`video-to-gif`](#video-to-gif) (stub)
- [`video-trim`](#video-trim) (stub)
- [`voice-recorder`](#voice-recorder) (stub)
- [`webcam-recorder`](#webcam-recorder) (stub)

## `dtmf-generator`

**DTMF Tone Generator** (implemented)

Telephone keypad tones for any number.

```bash
vu run dtmf-generator --seconds 0.1 --rate 8000 --out dtmf.wav "12#"
```

## `gif-maker-media`

**Images to GIF** (implemented)

Turn a set of images into an animated GIF.

```bash
vu run gif-maker-media --delay 50 --out out.gif a.png b.png
```

## `audio-converter`

**Audio to WAV Converter** (stub)

Convert MP3, M4A, Ogg, FLAC or video audio to WAV (16/24/32-bit, any sample rate).

```bash
vu --json run audio-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `audio-fade`

**Audio Fade In / Out** (stub)

Add smooth fades to a clip.

```bash
vu --json run audio-fade
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `audio-inspector`

**Audio Inspector** (stub)

Format, duration, sample rate, tags and waveform.

```bash
vu --json run audio-inspector
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `audio-joiner`

**Audio Joiner** (stub)

Merge several audio files into one, with gaps or crossfades.

```bash
vu --json run audio-joiner
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `audio-pitch`

**Pitch Shifter** (stub)

Shift pitch up or down in semitones, keeping the length.

```bash
vu --json run audio-pitch
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `audio-spectrogram`

**Audio Spectrogram** (stub)

See frequencies over time; find the dominant pitch.

```bash
vu --json run audio-spectrogram
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `audio-speed`

**Change Audio Speed** (stub)

Speed up or slow down audio (pitch follows, like a tape).

```bash
vu --json run audio-speed
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `audio-tempo`

**Change Tempo (Keep Pitch)** (stub)

Faster or slower audio without the chipmunk effect.

```bash
vu --json run audio-tempo
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `audio-trimmer`

**Audio Trimmer** (stub)

Cut a section of audio and save it as WAV.

```bash
vu --json run audio-trimmer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `audio-volume`

**Change Audio Volume** (stub)

Make audio louder or quieter, with fades.

```bash
vu --json run audio-volume
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `audio-waveform`

**Waveform Viewer** (stub)

Render a waveform image for any audio file.

```bash
vu --json run audio-waveform
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `binaural-beats`

**Binaural Beats** (stub)

Slightly different tones in each ear (headphones).

```bash
vu --json run binaural-beats
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `extract-audio`

**Extract Audio from Video** (stub)

Save a video’s soundtrack as WAV (trim and fade optional).

```bash
vu --json run extract-audio
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `frequency-sweep`

**Frequency Sweep** (stub)

A tone gliding from low to high, test speakers and hearing.

```bash
vu --json run frequency-sweep
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `mute-video`

**Remove Audio from Video** (stub)

A silent copy of your video.

```bash
vu --json run mute-video
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `normalize-audio`

**Normalize Audio** (stub)

Raise the level so the loudest peak hits a target.

```bash
vu --json run normalize-audio
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `remove-silence`

**Remove Silence** (stub)

Cut long pauses and trim silent starts and ends.

```bash
vu --json run remove-silence
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `reverse-audio`

**Reverse Audio** (stub)

Play a recording backwards.

```bash
vu --json run reverse-audio
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `screen-recorder`

**Screen Recorder** (stub)

Record your screen, a window or a tab, with mic and system audio.

```bash
vu --json run screen-recorder
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `stereo-to-mono`

**Stereo ↔ Mono** (stub)

Mix to mono, duplicate to stereo, swap or extract channels.

```bash
vu --json run stereo-to-mono
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `video-compress`

**Compress Video** (stub)

Smaller video by lowering resolution and bitrate.

```bash
vu --json run video-compress
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `video-converter`

**Video Converter (WebM / MP4)** (stub)

Re-encode a video to WebM or MP4, whatever this browser can encode.

```bash
vu --json run video-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `video-crop`

**Crop Video** (stub)

Crop to 1:1, 9:16, 4:5 or 16:9.

```bash
vu --json run video-crop
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `video-frames`

**Video Frame Extractor** (stub)

Save frames at any time or interval as images.

```bash
vu --json run video-frames
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `video-inspector`

**Video Metadata** (stub)

Duration, resolution and frame preview.

```bash
vu --json run video-inspector
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `video-resize`

**Resize Video** (stub)

Scale a video down to any size.

```bash
vu --json run video-resize
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `video-rotate`

**Rotate / Flip Video** (stub)

Turn a sideways video upright or mirror it.

```bash
vu --json run video-rotate
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `video-speed`

**Change Video Speed** (stub)

Speed up or slow down a video (audio pitch is kept).

```bash
vu --json run video-speed
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `video-thumbnails`

**Video Thumbnails** (stub)

A grid of evenly spaced thumbnails from a video.

```bash
vu --json run video-thumbnails
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `video-to-gif`

**Video to GIF** (stub)

Turn a short clip into an animated GIF.

```bash
vu --json run video-to-gif
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `video-trim`

**Trim Video** (stub)

Cut a clip out of a video and save it (re-encoded in real time).

```bash
vu --json run video-trim
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `voice-recorder`

**Voice Recorder** (stub)

Record audio from your microphone, save as WebM/M4A or WAV.

```bash
vu --json run voice-recorder
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `webcam-recorder`

**Webcam Recorder** (stub)

Record video from your camera and microphone.

```bash
vu --json run webcam-recorder
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.
