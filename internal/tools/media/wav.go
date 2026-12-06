package media

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func encodeWAV(samples []int16, rate int) ([]byte, error) {
	const blockAlign = 2
	if rate < 1 || uint64(rate) > math.MaxUint32/blockAlign {
		return nil, fmt.Errorf("sample rate out of range: %d", rate)
	}
	dataBytes := len(samples) * 2
	if dataBytes < 0 || uint64(dataBytes) > math.MaxUint32 || uint64(36+dataBytes) > math.MaxUint32 {
		return nil, fmt.Errorf("wav payload too large: %d samples", len(samples))
	}
	uRate := uint32(rate)
	uData := uint32(dataBytes)
	buf := make([]byte, 44+dataBytes)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(36)+uData)
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16)
	binary.LittleEndian.PutUint16(buf[20:22], 1)
	binary.LittleEndian.PutUint16(buf[22:24], 1)
	binary.LittleEndian.PutUint32(buf[24:28], uRate)
	binary.LittleEndian.PutUint32(buf[28:32], uRate*blockAlign)
	binary.LittleEndian.PutUint16(buf[32:34], blockAlign)
	binary.LittleEndian.PutUint16(buf[34:36], 16)
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uData)
	for i, s := range samples {
		binary.LittleEndian.PutUint16(buf[44+i*2:], uint16(s))
	}
	return buf, nil
}

func decodeWAVBytes(b []byte) ([]int16, int, error) {
	if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, 0, fmt.Errorf("not a WAV file")
	}
	end := uint64(binary.LittleEndian.Uint32(b[4:8])) + 8
	if end < 12 || end > uint64(len(b)) {
		return nil, 0, fmt.Errorf("invalid WAV RIFF size")
	}
	var format, data []byte
	for chunks := b[12:int(end)]; len(chunks) > 0; {
		if len(chunks) < 8 {
			return nil, 0, fmt.Errorf("truncated WAV chunk header")
		}
		size := uint64(binary.LittleEndian.Uint32(chunks[4:8]))
		paddedSize := size + size%2
		if paddedSize > uint64(len(chunks)-8) {
			return nil, 0, fmt.Errorf("truncated WAV %q chunk", chunks[:4])
		}
		payload := chunks[8 : 8+int(size)]
		switch string(chunks[:4]) {
		case "fmt ":
			if format != nil {
				return nil, 0, fmt.Errorf("duplicate WAV format chunk")
			}
			format = payload
		case "data":
			if data != nil {
				return nil, 0, fmt.Errorf("duplicate WAV data chunk")
			}
			data = payload
		}
		chunks = chunks[8+int(paddedSize):]
	}
	if len(format) < 16 {
		return nil, 0, fmt.Errorf("missing or short WAV format chunk")
	}
	if binary.LittleEndian.Uint16(format[:2]) != 1 || binary.LittleEndian.Uint16(format[2:4]) != 1 || binary.LittleEndian.Uint16(format[14:16]) != 16 {
		return nil, 0, fmt.Errorf("unsupported WAV format: expected 16-bit mono PCM")
	}
	rate := binary.LittleEndian.Uint32(format[4:8])
	byteRate := binary.LittleEndian.Uint32(format[8:12])
	blockAlign := binary.LittleEndian.Uint16(format[12:14])
	if rate == 0 || blockAlign != 2 || uint64(byteRate) != uint64(rate)*2 {
		return nil, 0, fmt.Errorf("invalid WAV sample rate or alignment")
	}
	if data == nil || len(data)%2 != 0 {
		return nil, 0, fmt.Errorf("missing or misaligned WAV data chunk")
	}
	samples := make([]int16, len(data)/2)
	for i := range samples {
		samples[i] = int16(binary.LittleEndian.Uint16(data[i*2:]))
	}
	return samples, int(rate), nil
}

func readWAV(in registry.Input) ([]int16, int, error) {
	b, err := toolutil.ReadBytes(in)
	if err != nil {
		return nil, 0, err
	}
	return decodeWAVBytes(b)
}

func emitWAV(in registry.Input, samples []int16, rate int) (registry.Output, error) {
	raw, err := encodeWAV(samples, rate)
	if err != nil {
		return registry.Output{}, err
	}
	return toolutil.EmitBytes(in, raw, "audio/wav", map[string]any{"rate": rate, "samples": len(samples)})
}

func applyGain(samples []int16, gain float64) {
	for i, s := range samples {
		v := float64(s) * gain
		samples[i] = int16(min(max(v, math.MinInt16), math.MaxInt16))
	}
}

func sineSamples(freq float64, seconds float64, rate int, amp float64) []int16 {
	n := int(seconds*float64(rate) + 0.5)
	if n < 1 {
		n = 1
	}
	out := make([]int16, n)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(rate)
		v := math.Sin(2 * math.Pi * freq * t)
		out[i] = int16(v * amp)
	}
	return out
}

func floatFlag(in registry.Input, key, def string) (float64, error) {
	v := toolutil.Flag(in, key, def)
	n, err := strconv.ParseFloat(v, 64)
	if err != nil || n <= 0 || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, fmt.Errorf("invalid --%s %q", key, v)
	}
	return n, nil
}

func intFlag(in registry.Input, key string, def int) (int, error) {
	v := toolutil.Flag(in, key, "")
	if v == "" {
		return def, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 1 || n > math.MaxInt || uint64(n) > math.MaxUint32 {
		return 0, fmt.Errorf("invalid --%s %q", key, v)
	}
	return int(n), nil
}
