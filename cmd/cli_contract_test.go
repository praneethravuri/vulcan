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

func TestStubJSONNoFangStderr(t *testing.T) {
	bin := buildTestBinary(t)
	c := exec.Command(bin, "--json", "run", "image-border")
	var stdout, stderr bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = &stderr
	err := c.Run()
	if err == nil {
		t.Fatal("expected stub failure")
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr should be empty in json mode, got %q", stderr.String())
	}
	var env output.Envelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout.String())
	}
	if env.OK || env.Error == nil || env.Error.Code != "stub" {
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
