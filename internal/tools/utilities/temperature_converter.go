package utilities

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func temperatureConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return registry.Output{}, fmt.Errorf("parse temperature: %w", err)
	}
	from := strings.ToUpper(toolutil.Flag(in, "from", "C"))
	to := strings.ToUpper(toolutil.Flag(in, "to", "F"))
	kelvin, err := toKelvin(v, from)
	if err != nil {
		return registry.Output{}, err
	}
	out, err := fromKelvin(kelvin, to)
	if err != nil {
		return registry.Output{}, err
	}
	line := fmt.Sprintf("%g %s = %g %s\n", v, from, out, to)
	return registry.Output{
		Stdout:      line,
		ContentType: "text/plain",
		Meta: map[string]any{
			"from":   from,
			"to":     to,
			"input":  v,
			"result": out,
		},
	}, nil
}

func toKelvin(v float64, unit string) (float64, error) {
	switch unit {
	case "C", "CELSIUS":
		return v + 273.15, nil
	case "F", "FAHRENHEIT":
		return (v-32)*5/9 + 273.15, nil
	case "K", "KELVIN":
		return v, nil
	default:
		return 0, fmt.Errorf("--from must be C, F, or K")
	}
}

func fromKelvin(k float64, unit string) (float64, error) {
	switch unit {
	case "C", "CELSIUS":
		return k - 273.15, nil
	case "F", "FAHRENHEIT":
		return (k-273.15)*9/5 + 32, nil
	case "K", "KELVIN":
		return k, nil
	default:
		return 0, fmt.Errorf("--to must be C, F, or K")
	}
}
