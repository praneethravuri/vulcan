package developer_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestChmodCalculatorOctal(t *testing.T) {
	tool := mustDevTool(t, "chmod-calculator")
	out, err := tool.Run(context.Background(), registry.Input{Args: []string{"755"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "rwxr-xr-x") {
		t.Fatalf("stdout=%q", out.Stdout)
	}
	if out.Meta["octal"] != "755" {
		t.Fatalf("meta=%v", out.Meta)
	}
}

func TestChmodCalculatorSymbolic(t *testing.T) {
	tool := mustDevTool(t, "chmod-calculator")
	out, err := tool.Run(context.Background(), registry.Input{Args: []string{"rwxr-xr-x"}})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["octal"] != "755" {
		t.Fatalf("meta=%v", out.Meta)
	}
}

func TestHtmlEntitiesEncodeDecode(t *testing.T) {
	tool := mustDevTool(t, "html-entities")
	enc, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{"<a&b>"},
		Flags: map[string]string{"mode": "encode"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(enc.Stdout, "&lt;") || !strings.Contains(enc.Stdout, "&amp;") {
		t.Fatalf("encode=%q", enc.Stdout)
	}
	dec, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{strings.TrimSpace(enc.Stdout)},
		Flags: map[string]string{"mode": "decode"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(dec.Stdout) != "<a&b>" {
		t.Fatalf("decode=%q", dec.Stdout)
	}
}

func TestHTTPStatusByCodeAndName(t *testing.T) {
	tool := mustDevTool(t, "http-status")
	byCode, err := tool.Run(context.Background(), registry.Input{Args: []string{"404"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(byCode.Stdout, "Not Found") {
		t.Fatalf("stdout=%q", byCode.Stdout)
	}
	byName, err := tool.Run(context.Background(), registry.Input{Args: []string{"Not Found"}})
	if err != nil {
		t.Fatal(err)
	}
	if byName.Meta["code"] != 404 && byName.Meta["code"] != float64(404) {
		t.Fatalf("meta=%v", byName.Meta)
	}
}

func TestRegexTesterMatches(t *testing.T) {
	tool := mustDevTool(t, "regex-tester")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{"abc123xyz"},
		Flags: map[string]string{"pattern": `([a-z]+)(\d+)`},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["matches"] == 0 {
		t.Fatalf("meta=%v stdout=%q", out.Meta, out.Stdout)
	}
}

func TestURLParserParts(t *testing.T) {
	tool := mustDevTool(t, "url-parser")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{"https://ex.com:8443/a/b?q=1#frag"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["scheme"] != "https" || out.Meta["host"] != "ex.com:8443" {
		t.Fatalf("meta=%v", out.Meta)
	}
	if out.Meta["path"] != "/a/b" || out.Meta["fragment"] != "frag" {
		t.Fatalf("meta=%v", out.Meta)
	}
}

func TestXMLFormatterPrettyAndReject(t *testing.T) {
	tool := mustDevTool(t, "xml-formatter")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{`<root><a>1</a></root>`},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "\n") || !strings.Contains(out.Stdout, "<a>") {
		t.Fatalf("stdout=%q", out.Stdout)
	}
	_, err = tool.Run(context.Background(), registry.Input{Args: []string{`<root>`}})
	if err == nil {
		t.Fatal("expected invalid xml error")
	}
}

func TestXMLValidatorRejectsMismatchedTags(t *testing.T) {
	tool := mustDevTool(t, "xml-validator")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{`<root><a>1</a></root>`},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Stdout != "valid\n" || out.Meta["valid"] != true {
		t.Fatalf("out=%+v", out)
	}
	_, err = tool.Run(context.Background(), registry.Input{Args: []string{`<foo></bar>`}})
	if err == nil || !strings.Contains(err.Error(), "not valid XML") {
		t.Fatalf("err=%v", err)
	}
}

func TestYAMLFormatterRejectsBrokenYAML(t *testing.T) {
	tool := mustDevTool(t, "yaml-formatter")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{"a: 1\nb: two\n"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "a:") {
		t.Fatalf("stdout=%q", out.Stdout)
	}
	_, err = tool.Run(context.Background(), registry.Input{
		Args: []string{":\n - this is not valid yaml: [\n"},
	})
	if err == nil || !strings.Contains(err.Error(), "invalid yaml") {
		t.Fatalf("err=%v", err)
	}
}

func TestSubnetCalculator(t *testing.T) {
	tool := mustDevTool(t, "subnet-calculator")
	out, err := tool.Run(context.Background(), registry.Input{Args: []string{"192.168.1.10/24"}})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["network"] != "192.168.1.0" || out.Meta["broadcast"] != "192.168.1.255" {
		t.Fatalf("meta=%v", out.Meta)
	}
}

func TestUserAgentParse(t *testing.T) {
	tool := mustDevTool(t, "user-agent")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["browser"] == "" && out.Meta["os"] == "" {
		t.Fatalf("meta=%v", out.Meta)
	}
}
