package cmd_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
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
	if total < 1 {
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
	if n := len(tools); n != total {
		t.Fatalf("tools len=%d total=%d (catalog is working tools only)", n, total)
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
	err = cmd.Execute(context.Background(), root, []string{"--json", "run", "image-border"})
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

func TestAuditFlagsAccepted(t *testing.T) {
	root, _, err := cmd.NewRoot()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs([]string{"run", "css-shadow", "--x", "5px", "--y", "6px"})
	if err := root.Execute(); err != nil {
		t.Fatalf("css-shadow: %v\n%s", err, buf.String())
	}
	if !strings.Contains(buf.String(), "5px") {
		t.Fatalf("stdout=%q", buf.String())
	}
}

func TestUTMBuilderAcceptsUTMFlags(t *testing.T) {
	root, _, err := cmd.NewRoot()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs([]string{
		"run", "utm-builder",
		"--url", "https://example.com/landing",
		"--source", "newsletter",
		"--medium", "email",
		"--campaign", "spring",
	})
	if err := root.Execute(); err != nil {
		t.Fatalf("utm-builder: %v\n%s", err, buf.String())
	}
	got := buf.String()
	if !strings.Contains(got, "utm_source=newsletter") || !strings.Contains(got, "utm_medium=email") || !strings.Contains(got, "utm_campaign=spring") {
		t.Fatalf("stdout=%q", got)
	}
}

func TestChecksumVerifyPlainKeepsReport(t *testing.T) {
	root, _, err := cmd.NewRoot()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	target := dir + "/a.txt"
	if err := os.WriteFile(target, []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	manifest := dir + "/bad.sha256"
	if err := os.WriteFile(manifest, []byte(strings.Repeat("0", 64)+"  "+target+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs([]string{"run", "checksum-verify", "--algo", "sha256", "--in", manifest})
	err = root.Execute()
	if err == nil || !strings.Contains(err.Error(), "checksum verification failed") {
		t.Fatalf("want failure, err=%v", err)
	}
	got := stdout.String()
	if !strings.Contains(got, `"ok": false`) || !strings.Contains(got, target) || !strings.Contains(got, "mismatch") {
		t.Fatalf("stdout missing report: %q stderr=%q", got, stderr.String())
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
