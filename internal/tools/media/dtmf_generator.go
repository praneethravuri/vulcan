package media

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

var dtmfFreq = map[rune][2]float64{
	'1': {697, 1209},
	'2': {697, 1336},
	'3': {697, 1477},
	'A': {697, 1633},
	'a': {697, 1633},
	'4': {770, 1209},
	'5': {770, 1336},
	'6': {770, 1477},
	'B': {770, 1633},
	'b': {770, 1633},
	'7': {852, 1209},
	'8': {852, 1336},
	'9': {852, 1477},
	'C': {852, 1633},
	'c': {852, 1633},
	'*': {941, 1209},
	'0': {941, 1336},
	'#': {941, 1477},
	'D': {941, 1633},
	'd': {941, 1633},
}

func dtmfGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	digits, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	digits = strings.TrimSpace(digits)
	if digits == "" {
		return registry.Output{}, fmt.Errorf("provide DTMF digit string as args or stdin")
	}
	seconds, err := floatFlag(in, "seconds", "0.2")
	if err != nil {
		return registry.Output{}, err
	}
	rate, err := intFlag(in, "rate", 44100)
	if err != nil {
		return registry.Output{}, err
	}
	gap := 0.05
	var samples []int16
	for _, ch := range digits {
		freqs, ok := dtmfFreq[ch]
		if !ok {
			if ch == ' ' || ch == '-' {
				continue
			}
			return registry.Output{}, fmt.Errorf("invalid DTMF digit %q", string(ch))
		}
		tone := dtmfTone(freqs[0], freqs[1], seconds, rate)
		samples = append(samples, tone...)
		gapN := int(gap * float64(rate))
		samples = append(samples, make([]int16, gapN)...)
	}
	data, err := encodeWAV(samples, rate)
	if err != nil {
		return registry.Output{}, err
	}
	return toolutil.EmitBytes(in, data, "audio/wav", map[string]any{
		"digits":  digits,
		"seconds": seconds,
		"rate":    rate,
	})
}

func dtmfTone(f1, f2, seconds float64, rate int) []int16 {
	n := int(seconds*float64(rate) + 0.5)
	if n < 1 {
		n = 1
	}
	out := make([]int16, n)
	amp := 0.35 * 32767
	for i := 0; i < n; i++ {
		t := float64(i) / float64(rate)
		v := math.Sin(2*math.Pi*f1*t) + math.Sin(2*math.Pi*f2*t)
		out[i] = int16(v * amp / 2)
	}
	return out
}
