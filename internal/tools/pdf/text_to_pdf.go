package pdf

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func textToPDF(ctx context.Context, in registry.Input) (registry.Output, error) {
	text, err := readTextInput(in)
	if err != nil {
		return registry.Output{}, err
	}
	if strings.TrimSpace(text) == "" {
		return registry.Output{}, fmt.Errorf("text-to-pdf requires non-empty text")
	}
	chunks := chunkText(text, 2800)
	pages := map[string]any{}
	for i, chunk := range chunks {
		pages[fmt.Sprintf("%d", i+1)] = map[string]any{
			"content": map[string]any{
				"text": []map[string]any{
					{
						"value":  chunk,
						"anchor": "tl",
						"dx":     40,
						"dy":     -40,
						"width":  515,
						"font": map[string]any{
							"name": "Helvetica",
							"size": 12,
						},
					},
				},
			},
		}
	}
	doc := map[string]any{
		"paper": "A4",
		"pages": pages,
	}
	payload, err := json.Marshal(doc)
	if err != nil {
		return registry.Output{}, fmt.Errorf("encode create json: %w", err)
	}
	var pdfBuf bytes.Buffer
	conf := model.NewDefaultConfiguration()
	if err := api.Create(ctx, nil, bytes.NewReader(payload), &pdfBuf, conf); err != nil {
		return registry.Output{}, fmt.Errorf("text-to-pdf: %w", err)
	}
	return toolutil.EmitBytes(in, pdfBuf.Bytes(), "application/pdf", map[string]any{
		"pages": len(chunks),
		"chars": utf8.RuneCountInString(text),
	})
}

func readTextInput(in registry.Input) (string, error) {
	if path := toolutil.Flag(in, "in", ""); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("read --in: %w", err)
		}
		return string(b), nil
	}
	return toolutil.ReadText(in)
}

func chunkText(s string, maxRunes int) []string {
	if maxRunes < 1 {
		maxRunes = 2800
	}
	runes := []rune(s)
	if len(runes) == 0 {
		return []string{""}
	}
	out := make([]string, 0, (len(runes)/maxRunes)+1)
	for len(runes) > 0 {
		n := maxRunes
		if n > len(runes) {
			n = len(runes)
		}
		if n < len(runes) {
			if cut := strings.LastIndexAny(string(runes[:n]), "\n "); cut > maxRunes/2 {
				n = cut + 1
			}
		}
		out = append(out, string(runes[:n]))
		runes = runes[n:]
	}
	return out
}
