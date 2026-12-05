package media

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("tone-generator", toneGenerator)
	reg.MustRegister("noise-generator", noiseGenerator)
	reg.MustRegister("dtmf-generator", dtmfGenerator)
	reg.MustRegister("gif-frames", gifFrames)
	reg.MustRegister("gif-maker", gifMaker)
	if _, ok := reg.Get("gif-maker-media"); ok {
		reg.MustRegister("gif-maker-media", gifMaker)
	}

	reg.MustRegister("audio-trimmer", audioTrim)
	reg.MustRegister("audio-fade", audioFade)
	reg.MustRegister("audio-volume", audioVolume)
	reg.MustRegister("normalize-audio", normalizeAudio)
	reg.MustRegister("reverse-audio", reverseAudio)
	reg.MustRegister("audio-speed", audioSpeed)
	reg.MustRegister("audio-tempo", audioTempo)
	reg.MustRegister("audio-pitch", audioPitch)
	reg.MustRegister("stereo-to-mono", stereoToMono)
	reg.MustRegister("audio-joiner", audioJoiner)
	reg.MustRegister("audio-inspector", audioInspector)
	reg.MustRegister("remove-silence", removeSilence)
	reg.MustRegister("frequency-sweep", frequencySweep)
	reg.MustRegister("binaural-beats", binauralBeats)
	reg.MustRegister("audio-waveform", audioWaveform)
	reg.MustRegister("audio-spectrogram", audioSpectrogram)
	reg.MustRegister("audio-converter", audioConverter)

	reg.MustRegister("video-trim", videoTrim)
	reg.MustRegister("video-compress", videoCompress)
	reg.MustRegister("video-converter", videoConverter)
	reg.MustRegister("video-crop", videoCrop)
	reg.MustRegister("video-resize", videoResize)
	reg.MustRegister("video-rotate", videoRotate)
	reg.MustRegister("video-speed", videoSpeed)
	reg.MustRegister("video-frames", videoFrames)
	reg.MustRegister("video-thumbnails", videoThumbnails)
	reg.MustRegister("video-to-gif", videoToGIF)
	reg.MustRegister("video-inspector", videoInspector)
	reg.MustRegister("extract-audio", extractAudio)
	reg.MustRegister("mute-video", muteVideo)
	reg.MustRegisterUnavailable("screen-recorder", "screen recording is unavailable in this environment")
	reg.MustRegisterUnavailable("webcam-recorder", "webcam recording is unavailable in this environment")
	reg.MustRegisterUnavailable("voice-recorder", "microphone capture is unavailable in this environment")
	reg.MustRegister("media-inspect", mediaInspect)
}
