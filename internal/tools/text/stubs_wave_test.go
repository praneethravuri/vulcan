package text_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestTextStubWaveBasics(t *testing.T) {
	cases := []struct {
		id   string
		in   registry.Input
		want string
	}{
		{"word-counter", registry.Input{Args: []string{"one two three"}}, "words: 3"},
		{"line-counter", registry.Input{Args: []string{"a\nb\n"}}, "lines: 2"},
		{"sentence-counter", registry.Input{Args: []string{"Hi. There! Ok?"}}, "sentences: 3"},
		{"paragraph-counter", registry.Input{Args: []string{"a\n\nb"}}, "paragraphs: 2"},
		{"reading-time", registry.Input{Args: []string{strings.Repeat("word ", 400)}}, "minutes:"},
		{"trim-whitespace", registry.Input{Args: []string{"  hi  "}}, "hi"},
		{"remove-empty-lines", registry.Input{Args: []string{"a\n\nb\n"}}, "a\nb\n"},
		{"remove-extra-spaces", registry.Input{Args: []string{"a   b"}}, "a b"},
		{"remove-duplicate-lines", registry.Input{Args: []string{"a\nb\na\n"}}, "a\nb\n"},
		{"sort-lines", registry.Input{Args: []string{"b\na\n"}}, "a\nb\n"},
		{"reverse-lines", registry.Input{Args: []string{"a\nb\n"}}, "b\na\n"},
		{"line-numbers", registry.Input{Args: []string{"a\nb"}}, "1\ta\n2\tb"},
		{"strip-html-tags", registry.Input{Args: []string{"<b>hi</b>"}}, "hi"},
		{"extract-emails", registry.Input{Args: []string{"mail me@x.com now"}}, "me@x.com"},
		{"extract-urls", registry.Input{Args: []string{"see https://ex.com/a"}}, "https://ex.com/a"},
		{"extract-hashtags", registry.Input{Args: []string{"hi #go #cli"}}, "#go\n#cli"},
		{"extract-mentions", registry.Input{Args: []string{"hi @sam"}}, "@sam"},
		{"extract-numbers", registry.Input{Args: []string{"a 12 b -3.5"}}, "12\n-3.5"},
		{"extract-phone-numbers", registry.Input{Args: []string{"call 555-123-4567"}}, "555-123-4567"},
		{"smart-quotes", registry.Input{Args: []string{`"hi" 'ok'`}}, "\u201chi\u201d"},
		{"text-cleaner", registry.Input{Args: []string{"A\u0000B  C"}}, "AB C"},
		{"text-analyzer", registry.Input{Args: []string{"Hello world"}}, "characters:"},
		{"duplicate-word-finder", registry.Input{Args: []string{"the cat and the dog"}}, "the"},
		{"shuffle-lines", registry.Input{Args: []string{"a\nb\nc\n"}, Flags: map[string]string{"seed": "1"}}, "\n"},
		{"bold-text-generator", registry.Input{Args: []string{"AB"}}, "𝐀𝐁"},
		{"italic-text-generator", registry.Input{Args: []string{"AB"}}, "𝐴𝐵"},
		{"small-caps-text", registry.Input{Args: []string{"Ab"}}, "ᴀʙ"},
		{"upside-down-text", registry.Input{Args: []string{"ab"}}, "qɐ"},
		{"strikethrough-text", registry.Input{Args: []string{"ab"}}, "a\u0336b\u0336"},
		{"bubble-text", registry.Input{Args: []string{"AB"}}, "ⒶⒷ"},
		{"html-to-markdown", registry.Input{Args: []string{"<h1>Hi</h1><p>Ok</p>"}}, "# Hi"},
		{"markdown-toc", registry.Input{Args: []string{"# A\n\n## B\n"}}, "- [A]"},
		{"markdown-link-extractor", registry.Input{Args: []string{"[x](https://e.com)"}}, "https://e.com"},
		{"text-redactor", registry.Input{Args: []string{"ssn 123-45-6789"}, Flags: map[string]string{"pattern": `\d{3}-\d{2}-\d{4}`}}, "***"},
		{"fancy-to-plain-text", registry.Input{Args: []string{"𝐇𝐢"}}, "Hi"},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			tool := mustTextTool(t, tc.id)
			out, err := tool.Run(context.Background(), tc.in)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out.Stdout, tc.want) {
				t.Fatalf("stdout=%q want substring %q", out.Stdout, tc.want)
			}
		})
	}

	t.Run("encrypt-decrypt-roundtrip", func(t *testing.T) {
		enc := mustTextTool(t, "encrypt-text")
		dec := mustTextTool(t, "decrypt-text")
		flags := map[string]string{"passphrase": "pw"}
		out, err := enc.Run(context.Background(), registry.Input{Args: []string{"secret"}, Flags: flags})
		if err != nil {
			t.Fatal(err)
		}
		plain, err := dec.Run(context.Background(), registry.Input{Args: []string{strings.TrimSpace(out.Stdout)}, Flags: flags})
		if err != nil {
			t.Fatal(err)
		}
		if plain.Stdout != "secret" {
			t.Fatalf("got %q", plain.Stdout)
		}
	})
}
