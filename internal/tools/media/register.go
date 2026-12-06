package media

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	inputPath := registry.Flag("in", "", "Input file or directory path")
	binaryOutput := registry.Flag("out", "", "Output file path (omit for base64)")
	outputDir := registry.Flag("out", "", "Output directory")

	reg.MustRegister("tone-generator", toneGenerator,
		registry.Flag("freq", 440.0, "Tone frequency in Hz"),
		binaryOutput,
		registry.Flag("rate", 44100, "Sample rate in Hz"),
		registry.Flag("seconds", 1.0, "Duration in seconds"),
	)
	reg.MustRegister("noise-generator", noiseGenerator,
		binaryOutput,
		registry.Flag("rate", 44100, "Sample rate in Hz"),
		registry.Flag("seconds", 1.0, "Duration in seconds"),
	)
	reg.MustRegister("dtmf-generator", dtmfGenerator,
		binaryOutput,
		registry.Flag("rate", 44100, "Sample rate in Hz"),
		registry.Flag("seconds", 0.2, "Duration in seconds"),
	)
	reg.MustRegister("gif-frames", gifFrames,
		inputPath,
		outputDir,
	)
	reg.MustRegister("gif-maker", gifMaker,
		registry.Flag("delay", 100, "GIF frame delay in milliseconds"),
		inputPath,
		binaryOutput,
	)

	reg.MustRegister("audio-trimmer", audioTrim,
		inputPath,
		binaryOutput,
		registry.Flag("seconds", 1.0, "Clip duration in seconds"),
		registry.Flag("start", 0.0, "Start offset in seconds"),
	)
	reg.MustRegister("audio-fade", audioFade,
		inputPath,
		binaryOutput,
		registry.Flag("seconds", 0.1, "Fade duration in seconds"),
	)
	reg.MustRegister("audio-volume", audioVolume,
		registry.Flag("gain", 1.0, "Amplitude multiplier"),
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("normalize-audio", normalizeAudio,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("reverse-audio", reverseAudio,
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("audio-speed", audioSpeed,
		registry.Flag("factor", 1.0, "Playback speed multiplier"),
		inputPath,
		binaryOutput,
	)
	reg.MustRegister("audio-joiner", audioJoiner,
		binaryOutput,
	)
	reg.MustRegister("audio-inspector", audioInspector,
		inputPath,
	)
	reg.MustRegister("frequency-sweep", frequencySweep,
		registry.Flag("from", 200.0, "Starting frequency in Hz"),
		binaryOutput,
		registry.Flag("rate", 44100, "Sample rate in Hz"),
		registry.Flag("seconds", 1.0, "Duration in seconds"),
		registry.Flag("to", 2000.0, "Ending frequency in Hz"),
	)
	reg.MustRegister("audio-waveform", audioWaveform,
		inputPath,
		binaryOutput,
	)

}
