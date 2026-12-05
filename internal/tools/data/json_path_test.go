package data_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/data"
)

func TestJSONPathPreservesLargeIntegersAndArrays(t *testing.T) {
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg := registry.New(file)
	data.Register(reg)
	tool, ok := reg.Get("json-path")
	if !ok {
		t.Fatal("missing json-path")
	}
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`{"id":9007199254740993,"items":[{"n":1},{"n":2}]}`},
		Flags: map[string]string{"path": "$.id"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "9007199254740993") {
		t.Fatalf("stdout=%q", out.Stdout)
	}
	out, err = tool.Run(context.Background(), registry.Input{
		Args:  []string{`{"items":[{"n":1},{"n":2}]}`},
		Flags: map[string]string{"path": "$.items[1].n"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.Stdout) != "2" {
		t.Fatalf("stdout=%q", out.Stdout)
	}
}

func TestJSONPathQuotedKeyWithBracket(t *testing.T) {
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg := registry.New(file)
	data.Register(reg)
	tool, ok := reg.Get("json-path")
	if !ok {
		t.Fatal("missing json-path")
	}
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`{"a]b":{"c":9}}`},
		Flags: map[string]string{"path": `$['a]b'].c`},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.Stdout) != "9" {
		t.Fatalf("stdout=%q", out.Stdout)
	}
	out, err = tool.Run(context.Background(), registry.Input{
		Args:  []string{`{"x]y":1}`},
		Flags: map[string]string{"path": `$["x]y"]`},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.Stdout) != "1" {
		t.Fatalf("stdout=%q", out.Stdout)
	}
}
