package developer_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestDeveloperStubWave(t *testing.T) {
	cases := []struct {
		id   string
		in   registry.Input
		want string
	}{
		{"snake-case", registry.Input{Args: []string{"Hello World"}}, "hello_world"},
		{"rot13", registry.Input{Args: []string{"abc"}}, "nop"},
		{"regex-escape", registry.Input{Args: []string{"a+b"}}, `a\+b`},
		{"slug-generator", registry.Input{Args: []string{"Hello World"}}, "hello-world"},
		{"morse-code", registry.Input{Args: []string{"SOS"}}, "... --- ..."},
		{"contrast-checker", registry.Input{Flags: map[string]string{"fg": "#000", "bg": "#fff"}}, "ratio="},
		{"curl-generator", registry.Input{Flags: map[string]string{"url": "https://x.test"}}, "curl"},
		{"semver-calculator", registry.Input{Args: []string{"1.2.3"}, Flags: map[string]string{"bump": "minor"}}, "1.3.0"},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			tool := mustDevTool(t, tc.id)
			out, err := tool.Run(context.Background(), tc.in)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out.Stdout, tc.want) {
				t.Fatalf("stdout=%q want %q", out.Stdout, tc.want)
			}
		})
	}
}
