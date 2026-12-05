package data_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestJSONPatchReplace(t *testing.T) {
	tool := mustDataTool(t, "json-patch")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{
			`{"a":1,"b":[1],"h":"<b>"}`,
			`[{"op":"replace","path":"/a","value":2}]`,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out.Stdout), &got); err != nil {
		t.Fatal(err)
	}
	if got["a"] != float64(2) {
		t.Fatalf("a=%v stdout=%s", got["a"], out.Stdout)
	}
	if !strings.Contains(out.Stdout, "<b>") || strings.Contains(out.Stdout, `\u003c`) {
		t.Fatalf("html escaped: %s", out.Stdout)
	}
}

func TestJSONPatchNoPartialOutput(t *testing.T) {
	tool := mustDataTool(t, "json-patch")
	in := registry.Input{
		Args: []string{
			`{"a":1}`,
			`[{"op":"replace","path":"/a","value":2},{"op":"remove","path":"/nope"}]`,
		},
	}
	out, err := tool.Run(context.Background(), in)
	if err == nil || !strings.Contains(err.Error(), "op 1") || !strings.Contains(err.Error(), "/nope") {
		t.Fatalf("err=%v", err)
	}
	if out.Stdout != "" {
		t.Fatalf("partial document %q", out.Stdout)
	}
	again, err2 := tool.Run(context.Background(), in)
	if err2 == nil || err2.Error() != err.Error() || again.Stdout != "" {
		t.Fatalf("err=%v again=%v stdout=%q", err2, err, again.Stdout)
	}
}

func TestJSONPatchStdinDocument(t *testing.T) {
	tool := mustDataTool(t, "json-patch")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader(`{"a":1}`),
		Args:  []string{`[{"op":"add","path":"/b","value":true}]`},
	})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out.Stdout), &got); err != nil {
		t.Fatal(err)
	}
	if got["b"] != true {
		t.Fatalf("stdout=%s", out.Stdout)
	}
}

func TestJSONPatchRejectsNegativeIndex(t *testing.T) {
	tool := mustDataTool(t, "json-patch")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{
			`{"a":[1,2,3]}`,
			`[{"op":"remove","path":"/a/-1"}]`,
		},
	})
	if err == nil || !strings.Contains(err.Error(), "op 0") {
		t.Fatalf("err=%v", err)
	}
	if out.Stdout != "" {
		t.Fatalf("partial document %q", out.Stdout)
	}
}

func TestJSONPatchTestFailure(t *testing.T) {
	tool := mustDataTool(t, "json-patch")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{
			`{"a":1}`,
			`[{"op":"test","path":"/a","value":2}]`,
		},
	})
	if err == nil || !strings.Contains(err.Error(), "/a") {
		t.Fatalf("err=%v", err)
	}
	if out.Stdout != "" {
		t.Fatalf("partial document %q", out.Stdout)
	}
}
