package developer_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/developer"
)

func TestUUIDGeneratorRejectsVersion5(t *testing.T) {
	tool := mustDevTool(t, "uuid-generator")
	_, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"version": "5"},
	})
	if err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("err=%v", err)
	}
}

func TestUUIDGeneratorRejectsZeroCount(t *testing.T) {
	tool := mustDevTool(t, "uuid-generator")
	_, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"count": "0"},
	})
	if err == nil || !strings.Contains(err.Error(), ">= 1") {
		t.Fatalf("err=%v", err)
	}
}

func TestBase64DecodeBinaryUsesBase64Meta(t *testing.T) {
	tool := mustDevTool(t, "base64-decode")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{"/w=="},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["encoding"] != "base64" {
		t.Fatalf("meta=%v stdout=%q", out.Meta, out.Stdout)
	}
	if strings.Contains(out.Stdout, "\ufffd") {
		t.Fatalf("replacement char in stdout: %q", out.Stdout)
	}
}

func mustDevTool(t *testing.T, id string) *registry.Tool {
	t.Helper()
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg := registry.New(file)
	developer.Register(reg)
	tool, ok := reg.Get(id)
	if !ok {
		t.Fatalf("missing %s", id)
	}
	return tool
}
