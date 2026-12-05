package cmd_test

import (
	"bytes"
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
	root.SetArgs([]string{"describe", "unknown-tool-vulcan-test", "--json"})
	err = root.Execute()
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
	root.SetArgs([]string{"list", "--json", "--status", "unknown"})
	err = root.Execute()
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
