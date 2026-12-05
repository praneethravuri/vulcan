package media

import (
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strconv"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func readWAV(in registry.Input) ([]int16, int, error) {
	b, err := toolutil.ReadBytes(in)
	if err != nil {
		return nil, 0, err
	}
	if len(b) < 44 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, 0, fmt.Errorf("not a WAV file")
	}
	rate := int(binary.LittleEndian.Uint32(b[24:28]))
	data := b[44:]
	samples := make([]int16, len(data)/2)
	for i := range samples {
		samples[i] = int16(binary.LittleEndian.Uint16(data[i*2:]))
	}
	return samples, rate, nil
}

func emitWAV(in registry.Input, samples []int16, rate int) (registry.Output, error) {
	raw, err := encodeWAV(samples, rate)
	if err != nil {
		return registry.Output{}, err
	}
	return toolutil.EmitBytes(in, raw, "audio/wav", map[string]any{"rate": rate, "samples": len(samples)})
}

func audioTrim(ctx context.Context, in registry.Input) (registry.Output, error) {
	samples, rate, err := readWAV(in)
	if err != nil {
		return registry.Output{}, err
	}
	start, _ := strconv.ParseFloat(toolutil.Flag(in, "start", "0"), 64)
	dur, err2 := floatFlag(in, "seconds", "1")
	if err2 != nil {
		return registry.Output{}, err2
	}
	a := int(start * float64(rate))
	b := a + int(dur*float64(rate))
	if a < 0 {
		a = 0
	}
	if b > len(samples) {
		b = len(samples)
	}
	if a >= b {
		return registry.Output{}, fmt.Errorf("empty trim range")
	}
	return emitWAV(in, samples[a:b], rate)
}

func audioFade(ctx context.Context, in registry.Input) (registry.Output, error) {
	samples, rate, err := readWAV(in)
	if err != nil {
		return registry.Output{}, err
	}
	fade, _ := floatFlag(in, "seconds", "0.1")
	n := int(fade * float64(rate))
	if n > len(samples) {
		n = len(samples)
	}
	out := append([]int16(nil), samples...)
	for i := 0; i < n; i++ {
		f := float64(i) / float64(n)
		out[i] = int16(float64(out[i]) * f)
		out[len(out)-1-i] = int16(float64(out[len(out)-1-i]) * f)
	}
	return emitWAV(in, out, rate)
}

func audioVolume(ctx context.Context, in registry.Input) (registry.Output, error) {
	samples, rate, err := readWAV(in)
	if err != nil {
		return registry.Output{}, err
	}
	gain, err := strconv.ParseFloat(toolutil.Flag(in, "gain", "1"), 64)
	if err != nil {
		return registry.Output{}, fmt.Errorf("invalid --gain")
	}
	out := make([]int16, len(samples))
	for i, s := range samples {
		v := float64(s) * gain
		if v > math.MaxInt16 {
			v = math.MaxInt16
		}
		if v < math.MinInt16 {
			v = math.MinInt16
		}
		out[i] = int16(v)
	}
	return emitWAV(in, out, rate)
}

func normalizeAudio(ctx context.Context, in registry.Input) (registry.Output, error) {
	samples, rate, err := readWAV(in)
	if err != nil {
		return registry.Output{}, err
	}
	var peak int16
	for _, s := range samples {
		if s < 0 {
			s = -s
		}
		if s > peak {
			peak = s
		}
	}
	if peak == 0 {
		return emitWAV(in, samples, rate)
	}
	gain := float64(math.MaxInt16) / float64(peak)
	return audioVolume(ctx, withMediaFlag(in, "gain", fmt.Sprintf("%g", gain)))
}

func reverseAudio(ctx context.Context, in registry.Input) (registry.Output, error) {
	samples, rate, err := readWAV(in)
	if err != nil {
		return registry.Output{}, err
	}
	out := append([]int16(nil), samples...)
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return emitWAV(in, out, rate)
}

func audioSpeed(ctx context.Context, in registry.Input) (registry.Output, error) {
	samples, rate, err := readWAV(in)
	if err != nil {
		return registry.Output{}, err
	}
	factor, _ := floatFlag(in, "factor", "1")
	if factor <= 0 {
		return registry.Output{}, fmt.Errorf("invalid --factor")
	}
	n := int(float64(len(samples)) / factor)
	out := make([]int16, n)
	for i := 0; i < n; i++ {
		src := int(float64(i) * factor)
		if src >= len(samples) {
			src = len(samples) - 1
		}
		out[i] = samples[src]
	}
	return emitWAV(in, out, rate)
}

func audioJoiner(ctx context.Context, in registry.Input) (registry.Output, error) {
	if len(in.Args) < 2 {
		return registry.Output{}, fmt.Errorf("need at least two wav paths")
	}
	var all []int16
	rate := 0
	for _, p := range in.Args {
		raw, err := os.ReadFile(p)
		if err != nil {
			return registry.Output{}, err
		}
		one := registry.Input{Flags: map[string]string{}}
		_ = one
		samples, r, err := decodeWAVBytes(raw)
		if err != nil {
			return registry.Output{}, err
		}
		if rate == 0 {
			rate = r
		}
		all = append(all, samples...)
	}
	return emitWAV(in, all, rate)
}

func decodeWAVBytes(b []byte) ([]int16, int, error) {
	if len(b) < 44 {
		return nil, 0, fmt.Errorf("short wav")
	}
	rate := int(binary.LittleEndian.Uint32(b[24:28]))
	data := b[44:]
	samples := make([]int16, len(data)/2)
	for i := range samples {
		samples[i] = int16(binary.LittleEndian.Uint16(data[i*2:]))
	}
	return samples, rate, nil
}

func audioInspector(ctx context.Context, in registry.Input) (registry.Output, error) {
	samples, rate, err := readWAV(in)
	if err != nil {
		return registry.Output{}, err
	}
	sec := float64(len(samples)) / float64(rate)
	return registry.Output{Stdout: fmt.Sprintf("rate=%d\nsamples=%d\nseconds=%g\n", rate, len(samples), sec), ContentType: "text/plain"}, nil
}

func frequencySweep(ctx context.Context, in registry.Input) (registry.Output, error) {
	seconds, _ := floatFlag(in, "seconds", "1")
	rate, _ := intFlag(in, "rate", 44100)
	from, _ := floatFlag(in, "from", "200")
	to, _ := floatFlag(in, "to", "2000")
	n := int(seconds * float64(rate))
	out := make([]int16, n)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(rate)
		freq := from + (to-from)*float64(i)/float64(n)
		out[i] = int16(math.Sin(2*math.Pi*freq*t) * 0.3 * math.MaxInt16)
	}
	return emitWAV(in, out, rate)
}

func audioWaveform(ctx context.Context, in registry.Input) (registry.Output, error) {
	samples, _, err := readWAV(in)
	if err != nil {
		return registry.Output{}, err
	}
	w, h := 800, 200
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		idx := x * len(samples) / w
		v := int(samples[idx])
		y := h/2 - v*h/2/math.MaxInt16
		if y < 0 {
			y = 0
		}
		if y >= h {
			y = h - 1
		}
		img.Set(x, y, color.NRGBA{R: 0, G: 200, B: 80, A: 255})
	}
	buf := &wbuf{}
	if err := png.Encode(buf, img); err != nil {
		return registry.Output{}, err
	}
	return toolutil.EmitBytes(in, buf.b, "image/png", map[string]any{"width": w, "height": h})
}

func withMediaFlag(in registry.Input, k, v string) registry.Input {
	flags := map[string]string{}
	for kk, vv := range in.Flags {
		flags[kk] = vv
	}
	flags[k] = v
	in.Flags = flags
	return in
}

type wbuf struct{ b []byte }

func (b *wbuf) Write(p []byte) (int, error) {
	b.b = append(b.b, p...)
	return len(p), nil
}
