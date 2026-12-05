# Media

Generate simple audio and GIF output without ffmpeg.

38 tools.

## Contents

- [`audio-converter`](#audio-converter)
- [`audio-fade`](#audio-fade)
- [`audio-inspector`](#audio-inspector)
- [`audio-joiner`](#audio-joiner)
- [`audio-pitch`](#audio-pitch)
- [`audio-spectrogram`](#audio-spectrogram)
- [`audio-speed`](#audio-speed)
- [`audio-tempo`](#audio-tempo)
- [`audio-trimmer`](#audio-trimmer)
- [`audio-volume`](#audio-volume)
- [`audio-waveform`](#audio-waveform)
- [`binaural-beats`](#binaural-beats)
- [`dtmf-generator`](#dtmf-generator)
- [`extract-audio`](#extract-audio)
- [`frequency-sweep`](#frequency-sweep)
- [`gif-maker-media`](#gif-maker-media)
- [`media-inspect`](#media-inspect)
- [`mute-video`](#mute-video)
- [`noise-generator`](#noise-generator)
- [`normalize-audio`](#normalize-audio)
- [`remove-silence`](#remove-silence)
- [`reverse-audio`](#reverse-audio)
- [`screen-recorder`](#screen-recorder)
- [`stereo-to-mono`](#stereo-to-mono)
- [`tone-generator`](#tone-generator)
- [`video-compress`](#video-compress)
- [`video-converter`](#video-converter)
- [`video-crop`](#video-crop)
- [`video-frames`](#video-frames)
- [`video-inspector`](#video-inspector)
- [`video-resize`](#video-resize)
- [`video-rotate`](#video-rotate)
- [`video-speed`](#video-speed)
- [`video-thumbnails`](#video-thumbnails)
- [`video-to-gif`](#video-to-gif)
- [`video-trim`](#video-trim)
- [`voice-recorder`](#voice-recorder)
- [`webcam-recorder`](#webcam-recorder)

## `audio-converter`

**Audio to WAV Converter**

Convert MP3, M4A, Ogg, FLAC or video audio to WAV (16/24/32-bit, any sample rate).

```bash
vu run audio-converter
```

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

## `audio-pitch`

**Pitch Shifter**

Shift pitch up or down in semitones, keeping the length.

```bash
vu run audio-pitch
```

## `audio-spectrogram`

**Audio Spectrogram**

See frequencies over time; find the dominant pitch.

```bash
vu run audio-spectrogram
```

## `audio-speed`

**Change Audio Speed**

Speed up or slow down audio (pitch follows, like a tape).

```bash
vu run audio-speed
```

## `audio-tempo`

**Change Tempo (Keep Pitch)**

Faster or slower audio without the chipmunk effect.

```bash
vu run audio-tempo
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

## `binaural-beats`

**Binaural Beats**

Slightly different tones in each ear (headphones).

```bash
vu run binaural-beats
```

## `dtmf-generator`

**DTMF Tone Generator**

Telephone keypad tones for any number.

```bash
vu run dtmf-generator --seconds 0.1 --rate 8000 --out dtmf.wav "12#"
```

## `extract-audio`

**Extract Audio from Video**

Save a video’s soundtrack as WAV (trim and fade optional).

```bash
vu run extract-audio
```

## `frequency-sweep`

**Frequency Sweep**

A tone gliding from low to high, test speakers and hearing.

```bash
vu run frequency-sweep
```

## `gif-maker-media`

**Images to GIF**

Turn a set of images into an animated GIF.

```bash
vu run gif-maker-media --delay 50 --out out.gif a.png b.png
```

## `media-inspect`

**Media Inspect**

ffprobe-backed media container and stream inspection.

```bash
vu run media-inspect
```

## `mute-video`

**Remove Audio from Video**

A silent copy of your video.

```bash
vu run mute-video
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

## `remove-silence`

**Remove Silence**

Cut long pauses and trim silent starts and ends.

```bash
vu run remove-silence
```

## `reverse-audio`

**Reverse Audio**

Play a recording backwards.

```bash
vu run reverse-audio
```

## `screen-recorder`

**Screen Recorder**

Record your screen, a window or a tab, with mic and system audio.

```bash
vu run screen-recorder
```

## `stereo-to-mono`

**Stereo ↔ Mono**

Mix to mono, duplicate to stereo, swap or extract channels.

```bash
vu run stereo-to-mono
```

## `tone-generator`

**Tone Generator**

Generate a sine-wave WAV tone.

```bash
vu run tone-generator --freq 440 --seconds 0.5 --rate 44100 --out tone.wav
```

## `video-compress`

**Compress Video**

Smaller video by lowering resolution and bitrate.

```bash
vu run video-compress
```

## `video-converter`

**Video Converter (WebM / MP4)**

Re-encode a video to WebM or MP4, whatever this browser can encode.

```bash
vu run video-converter
```

## `video-crop`

**Crop Video**

Crop to 1:1, 9:16, 4:5 or 16:9.

```bash
vu run video-crop
```

## `video-frames`

**Video Frame Extractor**

Save frames at any time or interval as images.

```bash
vu run video-frames
```

## `video-inspector`

**Video Metadata**

Duration, resolution and frame preview.

```bash
vu run video-inspector
```

## `video-resize`

**Resize Video**

Scale a video down to any size.

```bash
vu run video-resize
```

## `video-rotate`

**Rotate / Flip Video**

Turn a sideways video upright or mirror it.

```bash
vu run video-rotate
```

## `video-speed`

**Change Video Speed**

Speed up or slow down a video (audio pitch is kept).

```bash
vu run video-speed
```

## `video-thumbnails`

**Video Thumbnails**

A grid of evenly spaced thumbnails from a video.

```bash
vu run video-thumbnails
```

## `video-to-gif`

**Video to GIF**

Turn a short clip into an animated GIF.

```bash
vu run video-to-gif
```

## `video-trim`

**Trim Video**

Cut a clip out of a video and save it (re-encoded in real time).

```bash
vu run video-trim
```

## `voice-recorder`

**Voice Recorder**

Record audio from your microphone, save as WebM/M4A or WAV.

```bash
vu run voice-recorder
```

## `webcam-recorder`

**Webcam Recorder**

Record video from your camera and microphone.

```bash
vu run webcam-recorder
```
