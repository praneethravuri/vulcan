package data_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestJSONSchemaInfersNested(t *testing.T) {
	tool := mustDataTool(t, "json-schema")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{`{"user":{"name":"ada","age":1},"tags":["a",1],"empty":[]}`},
	})
	if err != nil {
		t.Fatal(err)
	}
	var sch map[string]any
	if err := json.Unmarshal([]byte(out.Stdout), &sch); err != nil {
		t.Fatal(err)
	}
	if sch["$schema"] != "https://json-schema.org/draft/2020-12/schema" {
		t.Fatalf("schema=%v", sch["$schema"])
	}
	props := sch["properties"].(map[string]any)
	user := props["user"].(map[string]any)
	userProps := user["properties"].(map[string]any)
	if userProps["name"].(map[string]any)["type"] != "string" {
		t.Fatalf("name=%v", userProps["name"])
	}
	if userProps["age"].(map[string]any)["type"] != "integer" {
		t.Fatalf("age=%v", userProps["age"])
	}
	req := stringList(t, user["required"])
	if strings.Join(req, ",") != "age,name" {
		t.Fatalf("required=%v", req)
	}
	items := props["tags"].(map[string]any)["items"].(map[string]any)
	if _, ok := items["anyOf"]; !ok {
		t.Fatalf("tags items=%v", items)
	}
	if _, ok := props["empty"].(map[string]any)["items"]; ok {
		t.Fatalf("empty array items=%v", props["empty"])
	}
}

func TestJSONSchemaValidateInstancePath(t *testing.T) {
	tool := mustDataTool(t, "json-schema")
	schema := `{"type":"object","properties":{"user":{"type":"object","properties":{"name":{"type":"string"}}}}}`
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{schema, `{"user":{"name":1}}`},
		Flags: map[string]string{"mode": "validate"},
	})
	if err == nil || !strings.Contains(err.Error(), "/user/name") || strings.Contains(err.Error(), "file://") {
		t.Fatalf("err=%v", err)
	}
	if out.Stdout != "" {
		t.Fatalf("stdout=%q", out.Stdout)
	}
}

func TestJSONSchemaValidateOK(t *testing.T) {
	tool := mustDataTool(t, "json-schema")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{
			`{"$schema":"https://json-schema.org/draft-07/schema#","type":"string"}`,
			`"ada"`,
		},
		Flags: map[string]string{"mode": "validate"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Stdout != "valid\n" {
		t.Fatalf("stdout=%q", out.Stdout)
	}
	if out.Meta["valid"] != true || out.Meta["draft"] != "draft-07" {
		t.Fatalf("meta=%v", out.Meta)
	}
}

func TestJSONSchemaValidateStdinInstance(t *testing.T) {
	tool := mustDataTool(t, "json-schema")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader("1\n"),
		Args:  []string{`{"type":"number"}`},
		Flags: map[string]string{"mode": "validate"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Stdout != "valid\n" || out.Meta["draft"] != "2020-12" {
		t.Fatalf("stdout=%q meta=%v", out.Stdout, out.Meta)
	}
}

func TestJSONSchemaRejectsBadMode(t *testing.T) {
	tool := mustDataTool(t, "json-schema")
	_, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`1`},
		Flags: map[string]string{"mode": "nope"},
	})
	if err == nil || !strings.Contains(err.Error(), "infer") || !strings.Contains(err.Error(), "validate") {
		t.Fatalf("err=%v", err)
	}
}

func TestJSONSchemaInferRejectsTrailing(t *testing.T) {
	tool := mustDataTool(t, "json-schema")
	_, err := tool.Run(context.Background(), registry.Input{Args: []string{`{}]`}})
	if err == nil {
		t.Fatal("expected trailing data error")
	}
}

func stringList(t *testing.T, v any) []string {
	t.Helper()
	raw, ok := v.([]any)
	if !ok {
		t.Fatalf("list type %T", v)
	}
	out := make([]string, len(raw))
	for i, item := range raw {
		out[i], ok = item.(string)
		if !ok {
			t.Fatalf("item %T", item)
		}
	}
	return out
}
