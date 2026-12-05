package media_test

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

type mediaInspectView struct {
	Format struct {
		FormatName string `json:"format_name"`
		NbStreams  int    `json:"nb_streams"`
	} `json:"format"`
	Streams []struct {
		CodecType  string `json:"codec_type"`
		SampleRate string `json:"sample_rate"`
	} `json:"streams"`
}

func TestMediaInspectFailsWithoutFFProbe(t *testing.T) {
	reg := newMediaReg(t)
	tool, ok := reg.Get("media-inspect")
	if !ok || tool.Status != registry.StatusImplemented || tool.Run == nil {
		t.Fatalf("media-inspect missing or not implemented")
	}
	dir := t.TempDir()
	wav := filepath.Join(dir, "tone.wav")
	tone, _ := reg.Get("tone-generator")
	if _, err := tone.Run(context.Background(), registry.Input{Flags: map[string]string{
		"freq":    "440",
		"seconds": "0.05",
		"rate":    "8000",
		"out":     wav,
	}}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	_, err := tool.Run(context.Background(), registry.Input{Flags: map[string]string{"in": wav}})
	if err == nil || !strings.Contains(err.Error(), "ffprobe not found") {
		t.Fatalf("media-inspect err=%v", err)
	}
	audio, _ := reg.Get("audio-inspector")
	out, err := audio.Run(context.Background(), registry.Input{Flags: map[string]string{"in": wav}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "rate=8000") {
		t.Fatalf("audio-inspector stdout=%q", out.Stdout)
	}
	video, _ := reg.Get("video-inspector")
	_, err = video.Run(context.Background(), registry.Input{Flags: map[string]string{"in": wav}})
	if err == nil || !strings.Contains(err.Error(), "ffprobe not found") {
		t.Fatalf("video-inspector err=%v", err)
	}
}

func TestMediaInspectWAV(t *testing.T) {
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe is not installed")
	}
	reg := newMediaReg(t)
	tool, _ := reg.Get("media-inspect")
	dir := t.TempDir()
	wav := filepath.Join(dir, "tone.wav")
	tone, _ := reg.Get("tone-generator")
	if _, err := tone.Run(context.Background(), registry.Input{Flags: map[string]string{
		"freq":    "440",
		"seconds": "0.05",
		"rate":    "8000",
		"out":     wav,
	}}); err != nil {
		t.Fatal(err)
	}
	out, err := tool.Run(context.Background(), registry.Input{Flags: map[string]string{"in": wav}})
	if err != nil {
		t.Fatal(err)
	}
	if out.ContentType != "application/json" {
		t.Fatalf("content_type=%q", out.ContentType)
	}
	var view mediaInspectView
	if err := json.Unmarshal([]byte(out.Stdout), &view); err != nil {
		t.Fatalf("json: %v stdout=%s", err, out.Stdout)
	}
	if !strings.Contains(view.Format.FormatName, "wav") || view.Format.NbStreams < 1 {
		t.Fatalf("format=%+v", view.Format)
	}
	if len(view.Streams) == 0 || view.Streams[0].CodecType != "audio" || view.Streams[0].SampleRate != "8000" {
		t.Fatalf("streams=%+v", view.Streams)
	}
}

func TestMediaInspectRequiresInput(t *testing.T) {
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe is not installed")
	}
	reg := newMediaReg(t)
	tool, _ := reg.Get("media-inspect")
	_, err := tool.Run(context.Background(), registry.Input{})
	if err == nil || !strings.Contains(err.Error(), "--in") {
		t.Fatalf("err=%v", err)
	}
}
