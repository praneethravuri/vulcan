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
	const channels = 1
	const bits = 16
	if rate < 1 || uint64(rate) > math.MaxUint32 {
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
	binary.LittleEndian.PutUint16(buf[22:24], channels)
	binary.LittleEndian.PutUint32(buf[24:28], uRate)
	binary.LittleEndian.PutUint32(buf[28:32], uRate*uint32(channels)*uint32(bits)/8)
	binary.LittleEndian.PutUint16(buf[32:34], uint16(channels*bits/8))
	binary.LittleEndian.PutUint16(buf[34:36], bits)
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uData)
	for i, s := range samples {
		binary.LittleEndian.PutUint16(buf[44+i*2:], uint16(s))
	}
	return buf, nil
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
