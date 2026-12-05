package data_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/data"
)

func TestJSONDiffStructural(t *testing.T) {
	tool := mustDataTool(t, "json-diff")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{`{"a":1,"b":{"c":2}}`, `{"a":1,"b":{"c":3},"d":4}`},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, ".b.c") {
		t.Fatalf("stdout=%q", out.Stdout)
	}
	if !strings.Contains(out.Stdout, ".d") {
		t.Fatalf("stdout=%q", out.Stdout)
	}
}

func TestJSONDiffIdentical(t *testing.T) {
	tool := mustDataTool(t, "json-diff")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{`{"z":1,"a":2}`, `{"a":2,"z":1}`},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["changes"] != 0 && out.Meta["changes"] != float64(0) {
		t.Fatalf("meta=%v stdout=%q", out.Meta, out.Stdout)
	}
}

func mustDataTool(t *testing.T, id string) *registry.Tool {
	t.Helper()
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg := registry.New(file)
	data.Register(reg)
	tool, ok := reg.Get(id)
	if !ok || tool.Run == nil {
		t.Fatalf("missing %s", id)
	}
	return tool
}
