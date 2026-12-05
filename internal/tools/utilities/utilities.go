package utilities

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/praneethravuri/agent-tools/internal/registry"
	"github.com/praneethravuri/agent-tools/internal/toolutil"
)

// Register wave-1 utilities tools.
func Register(reg *registry.Registry) {
	reg.MustRegister("bytes-converter", bytesConverter)
	reg.MustRegister("unix-timestamp", unixTimestamp)
	reg.MustRegister("timestamp-converter", timestampConverter)
}

func bytesConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	n, err := strconv.ParseFloat(strings.Fields(s)[0], 64)
	if err != nil {
		return registry.Output{}, fmt.Errorf("parse bytes: %w", err)
	}
	// If input looks like "1.5 KB", convert to bytes first.
	parts := strings.Fields(s)
	if len(parts) >= 2 {
		unit := strings.ToUpper(parts[1])
		mult := unitMult(unit)
		if mult == 0 && unit != "B" && unit != "BYTES" {
			return registry.Output{}, fmt.Errorf("unknown unit %q", parts[1])
		}
		if mult > 0 {
			n *= float64(mult)
		}
	}

	out := fmt.Sprintf("bytes: %.0f\nKB: %.4f\nMB: %.4f\nGB: %.6f\nKiB: %.4f\nMiB: %.4f\nGiB: %.6f\n",
		n, n/1e3, n/1e6, n/1e9, n/1024, n/(1024*1024), n/(1024*1024*1024))
	return registry.Output{
		Stdout:      out,
		ContentType: "text/plain",
		Meta: map[string]any{
			"bytes": n,
		},
	}, nil
}

func unitMult(unit string) int64 {
	switch strings.ToUpper(unit) {
	case "KB", "KILOBYTE", "KILOBYTES":
		return 1_000
	case "MB", "MEGABYTE", "MEGABYTES":
		return 1_000_000
	case "GB", "GIGABYTE", "GIGABYTES":
		return 1_000_000_000
	case "KIB", "KIBIBYTE", "KIBIBYTES":
		return 1024
	case "MIB", "MEBIBYTE", "MEBIBYTES":
		return 1024 * 1024
	case "GIB", "GIBIBYTE", "GIBIBYTES":
		return 1024 * 1024 * 1024
	default:
		return 0
	}
}

func unixTimestamp(ctx context.Context, in registry.Input) (registry.Output, error) {
	now := time.Now().UTC()
	if len(in.Args) > 0 || (in.Stdin != nil) {
		s, err := toolutil.ReadText(in)
		if err == nil && strings.TrimSpace(s) != "" {
			s = strings.TrimSpace(s)
			if sec, err := strconv.ParseInt(s, 10, 64); err == nil {
				t := time.Unix(sec, 0).UTC()
				out := fmt.Sprintf("unix: %d\nutc: %s\nlocal: %s\n", sec, t.Format(time.RFC3339), time.Unix(sec, 0).Format(time.RFC3339))
				return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"unix": sec}}, nil
			}
			t, err := time.Parse(time.RFC3339, s)
			if err != nil {
				t, err = time.Parse("2006-01-02 15:04:05", s)
			}
			if err != nil {
				return registry.Output{}, fmt.Errorf("parse timestamp: %w", err)
			}
			sec := t.Unix()
			out := fmt.Sprintf("unix: %d\nutc: %s\n", sec, t.UTC().Format(time.RFC3339))
			return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"unix": sec}}, nil
		}
	}
	sec := now.Unix()
	out := fmt.Sprintf("unix: %d\nutc: %s\n", sec, now.Format(time.RFC3339))
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"unix": sec}}, nil
}

func timestampConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	return unixTimestamp(ctx, in)
}
