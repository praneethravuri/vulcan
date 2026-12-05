package utilities

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func bytesConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	parts := strings.Fields(s)
	if len(parts) == 0 {
		return registry.Output{}, fmt.Errorf("empty input")
	}
	if len(parts) > 2 {
		return registry.Output{}, fmt.Errorf("unexpected tokens after unit: %q", strings.Join(parts[2:], " "))
	}
	n, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return registry.Output{}, fmt.Errorf("parse bytes: %w", err)
	}
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return registry.Output{}, fmt.Errorf("nonfinite byte value %q", parts[0])
	}
	if len(parts) == 2 {
		unit := strings.ToUpper(parts[1])
		mult := unitMult(unit)
		if mult == 0 && unit != "B" && unit != "BYTES" {
			return registry.Output{}, fmt.Errorf("unknown unit %q", parts[1])
		}
		if mult > 0 {
			n *= float64(mult)
		}
	}
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return registry.Output{}, fmt.Errorf("nonfinite result")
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
