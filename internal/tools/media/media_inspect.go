package media

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

type mediaContainer struct {
	FormatName string `json:"format_name"`
	Duration   string `json:"duration,omitempty"`
	Size       string `json:"size,omitempty"`
	BitRate    string `json:"bit_rate,omitempty"`
	NbStreams  int    `json:"nb_streams"`
}

type mediaStream struct {
	Index      int    `json:"index"`
	CodecType  string `json:"codec_type"`
	CodecName  string `json:"codec_name,omitempty"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
	SampleRate string `json:"sample_rate,omitempty"`
	Channels   int    `json:"channels,omitempty"`
	Duration   string `json:"duration,omitempty"`
}

type mediaInspectReport struct {
	Format  mediaContainer `json:"format"`
	Streams []mediaStream  `json:"streams"`
}

func mediaInspect(ctx context.Context, in registry.Input) (registry.Output, error) {
	if _, err := exec.LookPath("ffprobe"); err != nil {
		return registry.Output{}, fmt.Errorf("ffprobe not found")
	}
	path := toolutil.Flag(in, "in", "")
	if path == "" && len(in.Args) > 0 {
		path = in.Args[0]
	}
	if path == "" {
		return registry.Output{}, fmt.Errorf("--in is required")
	}
	cmd := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-print_format", "json", "-show_format", "-show_streams", path)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		return registry.Output{}, fmt.Errorf("ffprobe: %v: %s", err, msg)
	}
	report, err := parseFFProbe(stdout.Bytes())
	if err != nil {
		return registry.Output{}, err
	}
	raw, err := json.Marshal(report)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{
		Stdout:      string(raw) + "\n",
		ContentType: "application/json",
		Meta: map[string]any{
			"format":  report.Format.FormatName,
			"streams": len(report.Streams),
		},
	}, nil
}

func parseFFProbe(raw []byte) (mediaInspectReport, error) {
	var doc struct {
		Format struct {
			FormatName string `json:"format_name"`
			Duration   string `json:"duration"`
			Size       string `json:"size"`
			BitRate    string `json:"bit_rate"`
			NbStreams  int    `json:"nb_streams"`
		} `json:"format"`
		Streams []struct {
			Index      int    `json:"index"`
			CodecType  string `json:"codec_type"`
			CodecName  string `json:"codec_name"`
			Width      int    `json:"width"`
			Height     int    `json:"height"`
			SampleRate string `json:"sample_rate"`
			Channels   int    `json:"channels"`
			Duration   string `json:"duration"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return mediaInspectReport{}, fmt.Errorf("ffprobe: invalid json")
	}
	report := mediaInspectReport{
		Format: mediaContainer{
			FormatName: doc.Format.FormatName,
			Duration:   doc.Format.Duration,
			Size:       doc.Format.Size,
			BitRate:    doc.Format.BitRate,
			NbStreams:  doc.Format.NbStreams,
		},
		Streams: make([]mediaStream, 0, len(doc.Streams)),
	}
	if report.Format.NbStreams == 0 {
		report.Format.NbStreams = len(doc.Streams)
	}
	for _, stream := range doc.Streams {
		report.Streams = append(report.Streams, mediaStream{
			Index:      stream.Index,
			CodecType:  stream.CodecType,
			CodecName:  stream.CodecName,
			Width:      stream.Width,
			Height:     stream.Height,
			SampleRate: stream.SampleRate,
			Channels:   stream.Channels,
			Duration:   stream.Duration,
		})
	}
	return report, nil
}
