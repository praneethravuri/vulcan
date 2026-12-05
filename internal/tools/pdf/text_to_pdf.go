package pdf

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	pdffont "github.com/pdfcpu/pdfcpu/pkg/font"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

//go:embed fonts/vulcan-unicode.ttf
var embeddedUnicodeTTF []byte

var (
	pdfConfOnce sync.Once
	pdfConf     *model.Configuration
	pdfConfErr  error

	unicodeFontOnce sync.Once
	unicodeFontPath string
	unicodeFontErr  error
)

func textToPDF(ctx context.Context, in registry.Input) (registry.Output, error) {
	text, err := readTextInput(in)
	if err != nil {
		return registry.Output{}, err
	}
	if strings.TrimSpace(text) == "" {
		return registry.Output{}, fmt.Errorf("text-to-pdf requires non-empty text")
	}
	conf, err := vulcanPDFConfig()
	if err != nil {
		return registry.Output{}, err
	}
	fontName, err := resolvePDFFont(text, conf)
	if err != nil {
		return registry.Output{}, err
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
							"name": fontName,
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
	if err := api.Create(ctx, nil, bytes.NewReader(payload), &pdfBuf, conf); err != nil {
		return registry.Output{}, fmt.Errorf("text-to-pdf: %w", err)
	}
	return toolutil.EmitBytes(in, pdfBuf.Bytes(), "application/pdf", map[string]any{
		"pages": len(chunks),
		"chars": utf8.RuneCountInString(text),
		"font":  fontName,
	})
}

func vulcanPDFConfig() (*model.Configuration, error) {
	pdfConfOnce.Do(func() {
		root := filepath.Join(os.TempDir(), "vulcan-pdfcpu")
		if err := os.MkdirAll(root, 0o755); err != nil {
			pdfConfErr = fmt.Errorf("pdf config dir: %w", err)
			return
		}
		pdfConf, pdfConfErr = api.LoadConfiguration(api.ConfigurationOptions{Root: root})
		if pdfConfErr != nil {
			pdfConfErr = fmt.Errorf("pdf config: %w", pdfConfErr)
		}
	})
	return pdfConf, pdfConfErr
}

func resolvePDFFont(text string, conf *model.Configuration) (string, error) {
	if !needsUnicodeFont(text) {
		return "Helvetica", nil
	}
	fontDir, ok := conf.UserFontStore()
	if !ok {
		return "", fmt.Errorf("text-to-pdf: unicode font store unavailable")
	}
	path, err := materializeEmbeddedUnicodeFont()
	if err != nil {
		return "", err
	}
	report, err := pdffont.InstallTrueTypeFontResult(fontDir, path)
	if err != nil {
		return "", fmt.Errorf("text-to-pdf: install font: %w", err)
	}
	if len(report.Fonts) == 0 || report.Fonts[0].PostScriptName == "" {
		return "", fmt.Errorf("text-to-pdf: install font returned no name")
	}
	return report.Fonts[0].PostScriptName, nil
}

func materializeEmbeddedUnicodeFont() (string, error) {
	unicodeFontOnce.Do(func() {
		if len(embeddedUnicodeTTF) == 0 {
			unicodeFontErr = fmt.Errorf("text-to-pdf: embedded unicode font missing")
			return
		}
		dir := filepath.Join(os.TempDir(), "vulcan-pdfcpu-fonts")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			unicodeFontErr = fmt.Errorf("text-to-pdf: font dir: %w", err)
			return
		}
		path := filepath.Join(dir, "vulcan-unicode.ttf")
		if err := os.WriteFile(path, embeddedUnicodeTTF, 0o644); err != nil {
			unicodeFontErr = fmt.Errorf("text-to-pdf: write font: %w", err)
			return
		}
		unicodeFontPath = path
	})
	return unicodeFontPath, unicodeFontErr
}

func needsUnicodeFont(s string) bool {
	for _, r := range s {
		if r > 255 {
			return true
		}
	}
	return false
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
