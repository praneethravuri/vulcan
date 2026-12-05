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
}
