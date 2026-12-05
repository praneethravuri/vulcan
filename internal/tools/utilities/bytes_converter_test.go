package utilities_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/utilities"
)

func TestBytesConverterRejectsBlank(t *testing.T) {
	tool := mustTool(t, "bytes-converter")
	_, err := tool.Run(context.Background(), registry.Input{Args: []string{"   "}})
	if err == nil {
		t.Fatal("expected empty input error")
	}
}

func TestBytesConverterRejectsExtraTokens(t *testing.T) {
	tool := mustTool(t, "bytes-converter")
	_, err := tool.Run(context.Background(), registry.Input{Args: []string{"42 KB extra"}})
	if err == nil || !strings.Contains(err.Error(), "unexpected tokens") {
		t.Fatalf("err=%v", err)
	}
}

func TestBytesConverterRejectsNaN(t *testing.T) {
	tool := mustTool(t, "bytes-converter")
	_, err := tool.Run(context.Background(), registry.Input{Args: []string{"NaN"}})
	if err == nil || !strings.Contains(err.Error(), "nonfinite") {
		t.Fatalf("err=%v", err)
	}
}

func mustTool(t *testing.T, id string) *registry.Tool {
	t.Helper()
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg := registry.New(file)
	utilities.Register(reg)
	tool, ok := reg.Get(id)
	if !ok {
		t.Fatalf("missing %s", id)
	}
	return tool
}
