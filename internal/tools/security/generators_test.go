package security_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/security"
)

func TestGeneratorsRejectZeroLength(t *testing.T) {
	cases := []struct {
		id    string
		flags map[string]string
	}{
		{"password-generator", map[string]string{"length": "0"}},
		{"random-string", map[string]string{"length": "0"}},
		{"pin-generator", map[string]string{"length": "0"}},
		{"passphrase-generator", map[string]string{"count": "0"}},
		{"passphrase-generator", map[string]string{"words": "0"}},
	}
	for _, tc := range cases {
		tool := mustSecTool(t, tc.id)
		_, err := tool.Run(context.Background(), registry.Input{Flags: tc.flags})
		if err == nil || !strings.Contains(err.Error(), ">= 1") {
			t.Fatalf("%s flags=%v err=%v", tc.id, tc.flags, err)
		}
	}
}

func TestJWTDecoderPreservesLargeInt(t *testing.T) {
	tool := mustSecTool(t, "jwt-decoder")
	token := "eyJhbGciOiJub25lIn0.eyJuIjo5MDA3MTk5MjU0NzQwOTkzfQ."
	out, err := tool.Run(context.Background(), registry.Input{Args: []string{token}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "9007199254740993") {
		t.Fatalf("lost precision: %q", out.Stdout)
	}
}

func mustSecTool(t *testing.T, id string) *registry.Tool {
	t.Helper()
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg := registry.New(file)
	security.Register(reg)
	tool, ok := reg.Get(id)
	if !ok {
		t.Fatalf("missing %s", id)
	}
	return tool
}
