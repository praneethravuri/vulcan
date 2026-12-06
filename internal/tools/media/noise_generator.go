package media

import (
	"context"
	"math/rand"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func noiseGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	seconds, err := floatFlag(in, "seconds", "1")
	if err != nil {
		return registry.Output{}, err
	}
	rate, err := intFlag(in, "rate", 44100)
	if err != nil {
		return registry.Output{}, err
	}
	n := int(seconds*float64(rate) + 0.5)
	if n < 1 {
		n = 1
	}
	samples := make([]int16, n)
	rng := rand.New(rand.NewSource(1))
	amp := int32(9830)
	for i := range samples {
		samples[i] = int16(rng.Int31n(2*amp+1) - amp)
	}
	data, err := encodeWAV(samples, rate)
	if err != nil {
		return registry.Output{}, err
	}
	return toolutil.EmitBytes(in, data, "audio/wav", map[string]any{
		"kind":    "white",
		"seconds": seconds,
		"rate":    rate,
	})
}
