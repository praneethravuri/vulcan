package cmd_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/cmd"
	"github.com/praneethravuri/vulcan/internal/output"
)

func TestDescribeUnknownExitsError(t *testing.T) {
	root, _, err := cmd.NewRoot()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	root.SetOut(&buf)
	err = cmd.Execute(context.Background(), root, []string{"describe", "unknown-tool-vulcan-test", "--json"})
	if err == nil {
		t.Fatal("expected error")
	}
	var env output.Envelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("json: %v\n%s", err, buf.String())
	}
	if env.OK || env.Error == nil || env.Error.Code != "not_found" {
		t.Fatalf("envelope=%+v", env)
	}
}

func TestJSONRunErrorNoFangStderr(t *testing.T) {
	bin := buildTestBinary(t)
	c := exec.Command(bin, "--json", "run", "image-border")
	var stdout, stderr bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = &stderr
	err := c.Run()
	if err == nil {
		t.Fatal("expected missing-input failure")
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr should be empty in json mode, got %q", stderr.String())
	}
	var env output.Envelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout.String())
	}
	if env.OK || env.Error == nil || env.Error.Code == "stub" {
		t.Fatalf("envelope=%+v", env)
	}
}

func TestInvocationErrorHasOnePresentation(t *testing.T) {
	bin := buildTestBinary(t)
	cases := []struct {
		name string
		args []string
		code string
	}{
		{"unknown tool with usage-like name", []string{"--json", "run", "unknown command"}, "not_found"},
		{"unknown command", []string{"does-not-exist", "--json"}, "usage"},
		{"literal JSON flag after separator", []string{"run", "image-border", "--", "--json"}, ""},
		{"last JSON flag wins", []string{"--json", "run", "image-border", "--json=false"}, ""},
		{"JSON flag after bad value", []string{"run", "image-resize", "--width", "bad", "--json"}, "usage"},
		{"JSON flag after bad syntax", []string{"run", "image-resize", "---malformed", "--json"}, "usage"},
		{"JSON disabled after bad syntax", []string{"--json", "run", "image-resize", "---malformed", "--json=false"}, ""},
		{"JSON token used as a flag value", []string{"run", "regex-tester", "--pattern", "--json"}, ""},
		{"unknown tool option", []string{"run", "json-minifier", "--width", "20", "{}", "--json"}, "usage"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := exec.Command(bin, tc.args...)
			var stdout, stderr bytes.Buffer
			c.Stdout, c.Stderr = &stdout, &stderr
			if err := c.Run(); err == nil {
				t.Fatal("expected a command error")
			}
			if tc.code == "" {
				if stdout.Len() != 0 || stderr.Len() == 0 {
					t.Fatalf("stdout=%q stderr=%q", stdout.String(), stderr.String())
				}
				return
			}
			var env output.Envelope
			if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
				t.Fatalf("expected one envelope: %v\n%s", err, stdout.String())
			}
			if stderr.Len() != 0 || env.OK || env.Error == nil || env.Error.Code != tc.code {
				t.Fatalf("stdout=%q stderr=%q", stdout.String(), stderr.String())
			}
		})
	}
}

func TestToolOptionsDriveDescribeAndRunHelp(t *testing.T) {
	bin := buildTestBinary(t)
	out, err := exec.Command(bin, "describe", "image-resize", "--json").Output()
	if err != nil {
		t.Fatal(err)
	}
	var described struct {
		Data struct {
			Options []struct {
				Name string
				Type string
				Help string
			}
		}
	}
	if err := json.Unmarshal(out, &described); err != nil {
		t.Fatal(err)
	}
	options := make(map[string]string)
	for _, opt := range described.Data.Options {
		if opt.Help == "" {
			t.Fatalf("missing help for %s", opt.Name)
		}
		options[opt.Name] = opt.Type
	}
	if len(options) != 5 || options["width"] != "int" || options["percent"] != "float64" {
		t.Fatalf("image-resize options = %v", options)
	}
	out, err = exec.Command(bin, "run", "json-formatter", "--help").Output()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out, []byte("--indent")) || bytes.Contains(out, []byte("--width")) {
		t.Fatalf("unexpected help: %s", out)
	}
	out, err = exec.Command(bin, "run", "--minify", "json-formatter", `{ "a": 1 }`).Output()
	if err != nil || string(out) != "{\"a\":1}\n" {
		t.Fatalf("flag before tool ID: %q, %v", out, err)
	}
}

func TestToolOptionsPreserveExplicitValues(t *testing.T) {
	bin := buildTestBinary(t)
	cases := []struct {
		args []string
		key  string
		want any
	}{
		{[]string{"totp-generator", "--period", "030"}, "period", float64(30)},
		{[]string{"batch-rename", "--apply", "1", "--find", "old", "--replace", "new"}, "apply", false},
		{[]string{"passphrase-generator", "--words", "3"}, "words", float64(3)},
	}
	for _, tc := range cases {
		t.Run(tc.args[0], func(t *testing.T) {
			out, err := exec.Command(bin, append([]string{"--json", "run"}, tc.args...)...).CombinedOutput()
			if err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			var env struct {
				Data struct{ Meta map[string]any }
			}
			if err := json.Unmarshal(out, &env); err != nil {
				t.Fatal(err)
			}
			if got := env.Data.Meta[tc.key]; got != tc.want {
				t.Fatalf("%s=%v, want %v", tc.key, got, tc.want)
			}
		})
	}
}

func TestJSONUsageEnvelope(t *testing.T) {
	bin := buildTestBinary(t)
	c := exec.Command(bin, "--json", "run")
	var stdout, stderr bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = &stderr
	_ = c.Run()
	if stderr.Len() != 0 {
		t.Fatalf("stderr=%q", stderr.String())
	}
	var env output.Envelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout.String())
	}
	if env.OK || env.Error == nil || env.Error.Code != "usage" {
		t.Fatalf("envelope=%+v", env)
	}
}

func TestJSONInvalidFlagEnvelope(t *testing.T) {
	bin := buildTestBinary(t)
	c := exec.Command(bin, "--json", "run", "image-resize", "--width", "no")
	var stdout, stderr bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = &stderr
	_ = c.Run()
	if stderr.Len() != 0 {
		t.Fatalf("stderr=%q", stderr.String())
	}
	var env output.Envelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout.String())
	}
	if env.OK || env.Error == nil || env.Error.Code != "usage" {
		t.Fatalf("envelope=%+v", env)
	}
	if !strings.Contains(env.Error.Message, "invalid argument") {
		t.Fatalf("message=%q", env.Error.Message)
	}
}

func TestJSONEqualsTrueUsageEnvelope(t *testing.T) {
	bin := buildTestBinary(t)
	for _, jsonFlag := range []string{"--json=true", "--json=1"} {
		t.Run(jsonFlag, func(t *testing.T) {
			c := exec.Command(bin, "list", jsonFlag, "--quiet=invalid")
			var stdout, stderr bytes.Buffer
			c.Stdout = &stdout
			c.Stderr = &stderr
			err := c.Run()
			if err == nil {
				t.Fatal("expected failure")
			}
			if stderr.Len() != 0 {
				t.Fatalf("stderr=%q", stderr.String())
			}
			var env output.Envelope
			if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
				t.Fatalf("json: %v\n%s", err, stdout.String())
			}
			if env.Schema != output.Schema || env.OK || env.Error == nil || env.Error.Code != "usage" {
				t.Fatalf("envelope=%+v", env)
			}
			if !strings.Contains(strings.ToLower(env.Error.Message), "quiet") {
				t.Fatalf("message=%q", env.Error.Message)
			}
		})
	}
}

func TestZipCreateNoArgsSingleJSONEnvelope(t *testing.T) {
	bin := buildTestBinary(t)
	c := exec.Command(bin, "--json", "run", "zip-create")
	var stdout, stderr bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = &stderr
	err := c.Run()
	if err == nil {
		t.Fatal("expected failure")
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr=%q", stderr.String())
	}
	dec := json.NewDecoder(bytes.NewReader(stdout.Bytes()))
	var env output.Envelope
	if err := dec.Decode(&env); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout.String())
	}
	if env.OK || env.Error == nil || env.Error.Code != "run_failed" {
		t.Fatalf("envelope=%+v", env)
	}
	var extra output.Envelope
	if err := dec.Decode(&extra); err == nil {
		t.Fatalf("expected single JSON document, got second: %+v", extra)
	}
}

func TestListUnknownStatusJSON(t *testing.T) {
	root, _, err := cmd.NewRoot()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	root.SetOut(&buf)
	err = cmd.Execute(context.Background(), root, []string{"list", "--json", "--status", "unknown"})
	if err == nil {
		t.Fatal("expected error")
	}
	var env output.Envelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("json: %v\n%s", err, buf.String())
	}
	if env.Schema != output.Schema || env.OK || env.Error == nil {
		t.Fatalf("envelope=%+v", env)
	}
	if env.Error.Code != "usage" && env.Error.Code != "invalid_argument" {
		t.Fatalf("code=%q", env.Error.Code)
	}
	if !strings.Contains(strings.ToLower(env.Error.Message), "status") {
		t.Fatalf("message=%q", env.Error.Message)
	}
}

func buildTestBinary(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "vu")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = findModuleRoot(t)
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=auto")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return bin
}

func findModuleRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := wd
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
