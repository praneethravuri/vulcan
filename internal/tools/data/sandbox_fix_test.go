package data_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/data"
)

func TestJSONValidatorRejectsTrailingGarbage(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("json-validator")
	_, err := tool.Run(context.Background(), registry.Input{
		Args: []string{`{"a":1} trailing`},
	})
	if err == nil {
		t.Fatal("expected trailing garbage error")
	}
}

func TestJSONFormatterPreservesLargeInt(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("json-formatter")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`9007199254740993`},
		Flags: map[string]string{"indent": "0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "9007199254740993") {
		t.Fatalf("lost precision: %q", out.Stdout)
	}
}

func TestCSVToJSONRejectsDuplicateHeaders(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("csv-to-json")
	_, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader("a,a\nfirst,second\n"),
	})
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("err=%v", err)
	}
}

func TestYAMLJSONRejectsMultiDocument(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("yaml-json")
	_, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader("a: 1\n---\nb: 2\n"),
		Flags: map[string]string{"to": "json"},
	})
	if err == nil || !strings.Contains(err.Error(), "multi-document") {
		t.Fatalf("err=%v", err)
	}
}

func TestYAMLJSONPreservesLargeInt(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("yaml-json")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`{"x":9007199254740993}`},
		Flags: map[string]string{"to": "yaml"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "9007199254740993") {
		t.Fatalf("lost precision: %q", out.Stdout)
	}
}
