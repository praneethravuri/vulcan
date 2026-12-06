package developer_test

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestIPRangeToCIDRExactSlash24(t *testing.T) {
	tool := mustDevTool(t, "ip-range-to-cidr")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{"10.0.0.0", "10.0.0.255"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := strings.TrimSpace(out.Stdout)
	if got != "10.0.0.0/24" {
		t.Fatalf("stdout=%q want 10.0.0.0/24", got)
	}
}

func TestIPv6CalculatorAcceptsCIDR(t *testing.T) {
	tool := mustDevTool(t, "ipv6-calculator")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{"2001:db8::1/64"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "prefix") && !strings.Contains(out.Stdout, "/64") {
		t.Fatalf("stdout missing prefix analysis: %q", out.Stdout)
	}
	if !strings.Contains(out.Stdout, "2001:db8") {
		t.Fatalf("stdout missing address: %q", out.Stdout)
	}
}

func TestQueryStringParserUsesRawQuery(t *testing.T) {
	tool := mustDevTool(t, "query-string-parser")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{"https://example.com/search?q=hello%20world&page=2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.Stdout, "https://") || strings.Contains(out.Stdout, "example.com") {
		t.Fatalf("parsed full URL as query: %q", out.Stdout)
	}
	if !strings.Contains(out.Stdout, "q=hello world") {
		t.Fatalf("missing decoded q: %q", out.Stdout)
	}
	if !strings.Contains(out.Stdout, "page=2") {
		t.Fatalf("missing page: %q", out.Stdout)
	}
}

func TestSecretGeneratorEmitsEncodedSecret(t *testing.T) {
	tool := mustDevTool(t, "secret-generator")
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"length": "32"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := strings.TrimSpace(out.Stdout)
	alnumOnly := regexp.MustCompile(`^[A-Za-z0-9]+$`)
	if alnumOnly.MatchString(got) && len(got) == 32 {
		t.Fatalf("got charset alnum %q; want hex/Base64/Base64URL", got)
	}
	switch {
	case isHexSecret(got, 32):
	case isBase64Secret(got, 32):
	case isBase64URLSecret(got, 32):
	default:
		t.Fatalf("stdout=%q is not hex/Base64/Base64URL for 32 bytes", got)
	}
}

func TestUTMBuilderAppliesCampaignFlags(t *testing.T) {
	tool := mustDevTool(t, "utm-builder")
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{
			"url":      "https://example.com/landing",
			"source":   "newsletter",
			"medium":   "email",
			"campaign": "spring",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(strings.TrimSpace(out.Stdout))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("utm_source") != "newsletter" || q.Get("utm_medium") != "email" || q.Get("utm_campaign") != "spring" {
		t.Fatalf("stdout=%q", out.Stdout)
	}
}

func isHexSecret(s string, byteLen int) bool {
	if len(s) != byteLen*2 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func isBase64Secret(s string, byteLen int) bool {
	b, err := base64.StdEncoding.DecodeString(s)
	return err == nil && len(b) == byteLen
}

func isBase64URLSecret(s string, byteLen int) bool {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		b, err = base64.URLEncoding.DecodeString(s)
	}
	return err == nil && len(b) == byteLen
}
