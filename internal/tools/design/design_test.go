package design_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/design"
)

func TestAspectRatioRejectsZero(t *testing.T) {
	tool := mustDesign(t, "aspect-ratio")
	_, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"width": "0", "height": "0"},
	})
	if err == nil || !strings.Contains(err.Error(), ">") {
		t.Fatalf("err=%v", err)
	}
}

func TestGradientAngleAddsDeg(t *testing.T) {
	tool := mustDesign(t, "gradient-generator")
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"angle": "45", "from": "#111", "to": "#666"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "45deg") {
		t.Fatalf("stdout=%q", out.Stdout)
	}
}

func TestCSSShadowAcceptsPx(t *testing.T) {
	tool := mustDesign(t, "css-shadow")
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"x": "5px", "y": "6px"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "5px") || !strings.Contains(out.Stdout, "6px") {
		t.Fatalf("stdout=%q", out.Stdout)
	}
}

func mustDesign(t *testing.T, id string) *registry.Tool {
	t.Helper()
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg := registry.New(file)
	design.Register(reg)
	tool, ok := reg.Get(id)
	if !ok || tool.Run == nil {
		t.Fatalf("missing %s", id)
	}
	return tool
}
