package text_test

import (
	"context"
	"testing"
	"unicode"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/text"
)

func TestCaseConverterKeepsDecomposedAccent(t *testing.T) {
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg := registry.New(file)
	text.Register(reg)
	tool, _ := reg.Get("case-converter")
	nfd := "cafe\u0301"
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{nfd},
		Flags: map[string]string{"case": "snake"},
	})
	if err != nil {
		t.Fatal(err)
	}
	hasMark := false
	for _, r := range out.Stdout {
		if unicode.Is(unicode.Mn, r) {
			hasMark = true
		}
	}
	if !hasMark {
		t.Fatalf("combining mark dropped: %q", out.Stdout)
	}
}
