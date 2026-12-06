package media

import (
	"context"
	"fmt"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func toneGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	freq, err := floatFlag(in, "freq", "440")
	if err != nil {
		return registry.Output{}, err
	}
	seconds, err := floatFlag(in, "seconds", "1")
	if err != nil {
		return registry.Output{}, err
	}
	rate, err := intFlag(in, "rate", 44100)
	if err != nil {
		return registry.Output{}, err
	}
	if freq <= 0 {
		return registry.Output{}, fmt.Errorf("invalid --freq %v", freq)
	}
	samples := sineSamples(freq, seconds, rate, 0.4*32767)
	data, err := encodeWAV(samples, rate)
	if err != nil {
		return registry.Output{}, err
	}
	return toolutil.EmitBytes(in, data, "audio/wav", map[string]any{
		"freq":    freq,
		"seconds": seconds,
		"rate":    rate,
	})
}
