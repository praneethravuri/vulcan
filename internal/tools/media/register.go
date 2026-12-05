package media

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("tone-generator", toneGenerator)
	reg.MustRegister("noise-generator", noiseGenerator)
	reg.MustRegister("dtmf-generator", dtmfGenerator)
	reg.MustRegister("gif-frames", gifFrames)
	reg.MustRegister("gif-maker", gifMaker)

	reg.MustRegister("audio-trimmer", audioTrim)
	reg.MustRegister("audio-fade", audioFade)
	reg.MustRegister("audio-volume", audioVolume)
	reg.MustRegister("normalize-audio", normalizeAudio)
	reg.MustRegister("reverse-audio", reverseAudio)
	reg.MustRegister("audio-speed", audioSpeed)
	reg.MustRegister("audio-joiner", audioJoiner)
	reg.MustRegister("audio-inspector", audioInspector)
	reg.MustRegister("frequency-sweep", frequencySweep)
	reg.MustRegister("audio-waveform", audioWaveform)

}
