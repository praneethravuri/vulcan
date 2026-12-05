package utilities_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/utilities"
)

func TestPercentageOf(t *testing.T) {
	tool := mustUtilTool(t, "percentage-calculator")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{"10", "200"},
		Flags: map[string]string{"mode": "of"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "20") {
		t.Fatalf("stdout=%q", out.Stdout)
	}
}

func TestPercentageIs(t *testing.T) {
	tool := mustUtilTool(t, "percentage-calculator")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{"50", "200"},
		Flags: map[string]string{"mode": "is"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["result"] != 25.0 && out.Meta["result"] != float64(25) {
		t.Fatalf("meta=%v", out.Meta)
	}
}

func TestTemperatureConverter(t *testing.T) {
	tool := mustUtilTool(t, "temperature-converter")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{"100"},
		Flags: map[string]string{"from": "C", "to": "F"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["result"] != 212.0 && out.Meta["result"] != float64(212) {
		t.Fatalf("meta=%v stdout=%q", out.Meta, out.Stdout)
	}
}

func TestRomanNumerals(t *testing.T) {
	tool := mustUtilTool(t, "roman-numerals")
	toRoman, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{"42"},
		Flags: map[string]string{"to": "roman"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(toRoman.Stdout) != "XLII" {
		t.Fatalf("stdout=%q", toRoman.Stdout)
	}
	toInt, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{"XLII"},
		Flags: map[string]string{"to": "int"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if toInt.Meta["value"] != 42 && toInt.Meta["value"] != float64(42) {
		t.Fatalf("meta=%v", toInt.Meta)
	}
}

func mustUtilTool(t *testing.T, id string) *registry.Tool {
	t.Helper()
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg := registry.New(file)
	utilities.Register(reg)
	tool, ok := reg.Get(id)
	if !ok || tool.Run == nil {
		t.Fatalf("missing %s", id)
	}
	return tool
}
