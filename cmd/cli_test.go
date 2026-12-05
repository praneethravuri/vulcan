package cmd_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/cmd"
	"github.com/praneethravuri/vulcan/internal/output"
)

func TestHelpAndListJSON(t *testing.T) {
	root, reg, err := cmd.NewRoot()
	if err != nil {
		t.Fatal(err)
	}
	total, implemented := reg.Count()
	if total != 539 {
		t.Fatalf("total=%d", total)
	}
	if implemented < 5 {
		t.Fatalf("implemented=%d", implemented)
	}

	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetArgs([]string{"--help"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "vu") {
		t.Fatalf("help missing binary name: %q", buf.String())
	}

	buf.Reset()
	root.SetArgs([]string{"list", "--json"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var env output.Envelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("json: %v\n%s", err, buf.String())
	}
	if env.Schema != output.Schema || !env.OK {
		t.Fatalf("envelope=%+v", env)
	}
	data, ok := env.Data.(map[string]any)
	if !ok {
		t.Fatalf("data type %T", env.Data)
	}
	tools, ok := data["tools"].([]any)
	if !ok {
		t.Fatalf("tools type %T", data["tools"])
	}
	if n := len(tools); n >= total || n < total-20 {
		t.Fatalf("tools len=%d total=%d (default list hides unavailable)", n, total)
	}
}

func TestImplementedRunJSONError(t *testing.T) {
	root, _, err := cmd.NewRoot()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs([]string{"--json", "run", "image-border"})
	err = root.Execute()
	if err == nil {
		t.Fatal("expected missing-input error")
	}
	var env output.Envelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("json: %v\n%s", err, buf.String())
	}
	if env.OK || env.Error == nil || env.Error.Code == "stub" {
		t.Fatalf("envelope=%+v", env)
	}
}

func TestRunJSONPathAcceptsPath(t *testing.T) {
	root, _, err := cmd.NewRoot()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs([]string{"run", "json-path", `{"a":1}`, "--path", "$.a"})
	if err := root.Execute(); err != nil {
		t.Fatalf("run: %v\n%s", err, buf.String())
	}
	if strings.TrimSpace(buf.String()) != "1" {
		t.Fatalf("stdout=%q", buf.String())
	}
}

func TestDescribeImplemented(t *testing.T) {
	root, _, err := cmd.NewRoot()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetArgs([]string{"describe", "json-formatter", "--json"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"status": "implemented"`) {
		t.Fatalf("unexpected: %s", buf.String())
	}
}
