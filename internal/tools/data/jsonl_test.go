package data_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestJSONLValidatorCountsAndLineErrors(t *testing.T) {
	tool := mustDataTool(t, "jsonl-validator")
	in := "{\"a\":1}\n\nnot-json\n{\"b\":true}\n{]\n"
	out, err := tool.Run(context.Background(), registry.Input{Stdin: strings.NewReader(in)})
	if err == nil {
		t.Fatal("expected invalid jsonl")
	}
	if out.Stdout != "" {
		t.Fatalf("stdout=%q", out.Stdout)
	}
	var report struct {
		Valid   bool `json:"valid"`
		Records int  `json:"records"`
		Errors  []struct {
			Line  int    `json:"line"`
			Error string `json:"error"`
		} `json:"errors"`
	}
	raw, ok := strings.CutPrefix(err.Error(), "invalid jsonl\n")
	if !ok {
		t.Fatalf("err=%v", err)
	}
	if json.Unmarshal([]byte(raw), &report) != nil {
		t.Fatalf("err=%v", err)
	}
	if report.Valid || report.Records != 4 || len(report.Errors) != 2 {
		t.Fatalf("report=%+v", report)
	}
	if report.Errors[0].Line != 3 || report.Errors[1].Line != 5 {
		t.Fatalf("lines=%v %v", report.Errors[0].Line, report.Errors[1].Line)
	}
}

func TestJSONLValidatorSkipsBlank(t *testing.T) {
	tool := mustDataTool(t, "jsonl-validator")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader("\n{\"a\":1}\r\n   \r\n"),
	})
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		Valid   bool  `json:"valid"`
		Records int   `json:"records"`
		Errors  []any `json:"errors"`
	}
	if err := json.Unmarshal([]byte(out.Stdout), &report); err != nil {
		t.Fatal(err)
	}
	if !report.Valid || report.Records != 1 || len(report.Errors) != 0 {
		t.Fatalf("report=%+v stdout=%s", report, out.Stdout)
	}
}

func TestJSONLJSONToArray(t *testing.T) {
	tool := mustDataTool(t, "jsonl-json")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader("{\"a\":\"<b>\"}\n\n9007199254740993\n"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.Stdout, `\u003c`) || !strings.Contains(out.Stdout, "<b>") {
		t.Fatalf("stdout=%s", out.Stdout)
	}
	if !strings.Contains(out.Stdout, "9007199254740993") {
		t.Fatalf("lost integer: %s", out.Stdout)
	}
	var got []any
	if err := json.Unmarshal([]byte(out.Stdout), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len=%d stdout=%s", len(got), out.Stdout)
	}
}

func TestJSONLJSONRejectsInvalidRecord(t *testing.T) {
	tool := mustDataTool(t, "jsonl-json")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader("{\"a\":1}\n]\n{\"b\":2}\n"),
	})
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("err=%v", err)
	}
	if out.Stdout != "" {
		t.Fatalf("partial array %q", out.Stdout)
	}
}

func TestJSONLJSONArrayToLines(t *testing.T) {
	tool := mustDataTool(t, "jsonl-json")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`[{"a":"<b>"},9007199254740993]`},
		Flags: map[string]string{"to": "jsonl"},
	})
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(out.Stdout, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("lines=%q", lines)
	}
	if !strings.Contains(lines[0], "<b>") || strings.Contains(lines[0], `\u003c`) {
		t.Fatalf("line=%s", lines[0])
	}
	if lines[1] != "9007199254740993" {
		t.Fatalf("line=%s", lines[1])
	}
}

func TestJSONLJSONRejectsNonArray(t *testing.T) {
	tool := mustDataTool(t, "jsonl-json")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`{"a":1}`},
		Flags: map[string]string{"to": "jsonl"},
	})
	if err == nil || !strings.Contains(err.Error(), "array") {
		t.Fatalf("err=%v", err)
	}
	if out.Stdout != "" {
		t.Fatalf("stdout=%q", out.Stdout)
	}
}
