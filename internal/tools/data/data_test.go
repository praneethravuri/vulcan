package data_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/agent-tools/internal/catalog"
	"github.com/praneethravuri/agent-tools/internal/registry"
	"github.com/praneethravuri/agent-tools/internal/tools/data"
)

func TestJSONFormatter(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("json-formatter")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`{"b":1,"a":2}`},
		Flags: map[string]string{"indent": "2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, `"a"`) || !strings.Contains(out.Stdout, `"b"`) {
		t.Fatalf("unexpected output: %q", out.Stdout)
	}
}

func TestCSVToJSON(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("csv-to-json")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader("name,age\nalice,30\n"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, `"alice"`) {
		t.Fatalf("unexpected: %q", out.Stdout)
	}
}

func mustCatalog(t *testing.T) catalog.File {
	t.Helper()
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	return file
}
