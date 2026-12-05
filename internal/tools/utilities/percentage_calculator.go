package utilities

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func percentageCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	mode := strings.ToLower(toolutil.Flag(in, "mode", "of"))
	aStr := toolutil.Flag(in, "a", "")
	bStr := toolutil.Flag(in, "b", "")
	if aStr == "" || bStr == "" {
		if len(in.Args) >= 2 {
			aStr, bStr = in.Args[0], in.Args[1]
		} else {
			s, err := toolutil.ReadText(in)
			if err != nil {
				return registry.Output{}, err
			}
			parts := strings.Fields(s)
			if len(parts) < 2 {
				return registry.Output{}, fmt.Errorf("need two numbers (percent and value)")
			}
			aStr, bStr = parts[0], parts[1]
		}
	}
	a, err := strconv.ParseFloat(aStr, 64)
	if err != nil {
		return registry.Output{}, fmt.Errorf("parse first number: %w", err)
	}
	b, err := strconv.ParseFloat(bStr, 64)
	if err != nil {
		return registry.Output{}, fmt.Errorf("parse second number: %w", err)
	}
	var result float64
	var label string
	switch mode {
	case "of":
		result = a / 100 * b
		label = fmt.Sprintf("%g%% of %g = %g", a, b, result)
	case "is", "percent":
		if b == 0 {
			return registry.Output{}, fmt.Errorf("division by zero")
		}
		result = a / b * 100
		label = fmt.Sprintf("%g is %g%% of %g", a, result, b)
	case "change":
		if a == 0 {
			return registry.Output{}, fmt.Errorf("division by zero")
		}
		result = (b - a) / a * 100
		label = fmt.Sprintf("change from %g to %g = %g%%", a, b, result)
	default:
		return registry.Output{}, fmt.Errorf("--mode must be of, is, or change")
	}
	return registry.Output{
		Stdout:      label + "\n",
		ContentType: "text/plain",
		Meta: map[string]any{
			"mode":   mode,
			"a":      a,
			"b":      b,
			"result": result,
		},
	}, nil
}
