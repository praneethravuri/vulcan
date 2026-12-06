package media_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestNormalizeAudioFromStdin(t *testing.T) {
	tool, _ := newMediaReg(t).Get("normalize-audio")
	for _, tc := range []struct {
		name    string
		samples []int16
		want    []int16
	}{
		{"scale to full volume", []int16{10000, -5000, 0}, []int16{32767, -16383, 0}},
		{"negative full scale", []int16{-32768, 16384}, []int16{-32767, 16383}},
		{"silence", []int16{0, 0}, []int16{0, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := tool.Run(context.Background(), registry.Input{
				Stdin: bytes.NewReader(pcmWAV(8000, tc.samples, false)),
			})
			if err != nil {
				t.Fatal(err)
			}
			assertWAVOutput(t, out, 8000, tc.want)
		})
	}
}

func TestAudioWAVAncillaryChunks(t *testing.T) {
	reg := newMediaReg(t)
	first := pcmWAV(8000, []int16{100, -200}, true)
	inspector, _ := reg.Get("audio-inspector")
	out, err := inspector.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(first)})
	if err != nil {
		t.Fatal(err)
	}
	if out.Stdout != "rate=8000\nsamples=2\nseconds=0.00025\n" {
		t.Errorf("inspector stdout = %q", out.Stdout)
	}

	firstPath := writeWAVFixture(t, first)
	secondPath := writeWAVFixture(t, pcmWAV(8000, []int16{300}, false))
	joiner, _ := reg.Get("audio-joiner")
	out, err = joiner.Run(context.Background(), registry.Input{Args: []string{firstPath, secondPath}})
	if err != nil {
		t.Fatal(err)
	}
	assertWAVOutput(t, out, 8000, []int16{100, -200, 300})
}

func TestAudioWAVRejectsUnsupportedAndMalformedInput(t *testing.T) {
	reg := newMediaReg(t)
	common := pcmWAV(8000, []int16{100, -100}, false)
	for _, tc := range []struct {
		name     string
		mutate   func([]byte)
		truncate int
	}{
		{"bad magic", func(b []byte) { copy(b[:4], "bad!") }, 0},
		{"missing format", func(b []byte) { copy(b[12:16], "JUNK") }, 0},
		{"missing data", func(b []byte) { copy(b[36:40], "JUNK") }, 0},
		{"non PCM", func(b []byte) { b[20] = 3 }, 0},
		{"stereo PCM", func(b []byte) {
			b[22] = 2
			binary.LittleEndian.PutUint32(b[28:32], 32000)
			b[32] = 4
		}, 0},
		{"8-bit PCM", func(b []byte) {
			binary.LittleEndian.PutUint32(b[28:32], 8000)
			b[32] = 1
			b[34] = 8
		}, 0},
		{"zero rate", func(b []byte) { clear(b[24:32]) }, 0},
		{"invalid block alignment", func(b []byte) { b[32] = 4 }, 0},
		{"invalid byte rate", func(b []byte) { clear(b[28:32]) }, 0},
		{"oversized data chunk", func(b []byte) { b[40] = 6 }, 0},
		{"partial sample", func(b []byte) { b[40] = 3 }, 0},
		{"truncated container", nil, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			malformed := slices.Clone(common[:len(common)-tc.truncate])
			if tc.mutate != nil {
				tc.mutate(malformed)
			}
			inspector, _ := reg.Get("audio-inspector")
			if _, err := inspector.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(malformed)}); err == nil {
				t.Error("inspector accepted the WAV")
			}
			joiner, _ := reg.Get("audio-joiner")
			paths := []string{writeWAVFixture(t, common), writeWAVFixture(t, malformed)}
			if _, err := joiner.Run(context.Background(), registry.Input{Args: paths}); err == nil {
				t.Error("joiner accepted the WAV")
			}
		})
	}
}

func TestAudioJoinerRejectsMismatchedSampleRates(t *testing.T) {
	tool, _ := newMediaReg(t).Get("audio-joiner")
	paths := []string{
		writeWAVFixture(t, pcmWAV(8000, []int16{100}, false)),
		writeWAVFixture(t, pcmWAV(16000, []int16{-100}, false)),
	}
	if _, err := tool.Run(context.Background(), registry.Input{Args: paths}); err == nil {
		t.Fatal("joined files at different sample rates")
	}
}

func TestAudioWaveformReportsEmptyWAV(t *testing.T) {
	tool, _ := newMediaReg(t).Get("audio-waveform")
	if _, err := tool.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(pcmWAV(8000, nil, false))}); err == nil {
		t.Fatal("rendered a waveform without any samples")
	}
}

func pcmWAV(rate uint32, samples []int16, ancillary bool) []byte {
	raw := []byte("RIFF\x00\x00\x00\x00WAVE")
	if ancillary {
		raw = append(raw, "JUNK\x03\x00\x00\x00abc\x00"...)
	}
	raw = append(raw, "fmt \x10\x00\x00\x00\x01\x00\x01\x00"...)
	raw = binary.LittleEndian.AppendUint32(raw, rate)
	raw = binary.LittleEndian.AppendUint32(raw, rate*2)
	raw = append(raw, "\x02\x00\x10\x00data"...)
	raw = binary.LittleEndian.AppendUint32(raw, uint32(len(samples)*2))
	for _, s := range samples {
		raw = binary.LittleEndian.AppendUint16(raw, uint16(s))
	}
	if ancillary {
		raw = append(raw, "LIST\x04\x00\x00\x00INFO"...)
	}
	binary.LittleEndian.PutUint32(raw[4:8], uint32(len(raw)-8))
	return raw
}

func writeWAVFixture(t *testing.T, raw []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input.wav")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func assertWAVOutput(t *testing.T, out registry.Output, rate int, want []int16) {
	t.Helper()
	if out.ContentType != "audio/wav" || out.Meta["rate"] != rate || out.Meta["samples"] != len(want) {
		t.Fatalf("content type = %q, metadata = %v", out.ContentType, out.Meta)
	}
	raw := decodeB64(t, out.Stdout)
	assertWAV(t, raw, rate, 1, 16)
	if len(raw[44:]) != len(want)*2 {
		t.Fatalf("sample payload length = %d, want %d", len(raw[44:]), len(want)*2)
	}
	for i, v := range want {
		if got := int16(binary.LittleEndian.Uint16(raw[44+i*2:])); got != v {
			t.Errorf("sample %d = %d, want %d", i, got, v)
		}
	}
}
