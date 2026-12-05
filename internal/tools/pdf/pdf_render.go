package pdf

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

type pdfRenderReport struct {
	Renderer string   `json:"renderer"`
	DPI      int      `json:"dpi"`
	Format   string   `json:"format"`
	Pages    []int    `json:"pages"`
	Files    []string `json:"files"`
}

func pdfRender(ctx context.Context, in registry.Input) (registry.Output, error) {
	renderer := toolutil.Flag(in, "renderer", "")
	if renderer == "" {
		return registry.Output{}, fmt.Errorf("pdf-render: --renderer is required")
	}
	if renderer != "pdftoppm" {
		return registry.Output{}, fmt.Errorf("pdf-render: unknown renderer %q", renderer)
	}
	dpiText := toolutil.Flag(in, "dpi", "")
	if dpiText == "" {
		return registry.Output{}, fmt.Errorf("pdf-render: --dpi is required")
	}
	dpi, err := strconv.Atoi(dpiText)
	if err != nil || dpi < 1 || dpi > 600 {
		return registry.Output{}, fmt.Errorf("pdf-render: invalid --dpi %q", dpiText)
	}
	format := strings.ToLower(toolutil.Flag(in, "format", ""))
	imageFlag, ext, formatName, err := pdfRenderFormat(format)
	if err != nil {
		return registry.Output{}, err
	}
	outDir := toolutil.Flag(in, "out", "")
	if outDir == "" {
		return registry.Output{}, fmt.Errorf("pdf-render: --out directory is required")
	}
	if st, statErr := os.Stat(outDir); statErr == nil && !st.IsDir() {
		return registry.Output{}, fmt.Errorf("pdf-render: --out is not a directory")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return registry.Output{}, err
	}
	path := toolutil.Flag(in, "in", "")
	if path == "" && len(in.Args) > 0 {
		path = in.Args[0]
	}
	if path == "" {
		return registry.Output{}, fmt.Errorf("--in is required")
	}
	n, err := api.PageCountFile(ctx, path)
	if err != nil {
		return registry.Output{}, err
	}
	pages, err := selectPDFPages(toolutil.Flag(in, "pages", ""), n)
	if err != nil {
		return registry.Output{}, err
	}
	name, err := renderBaseName(path, toolutil.Flag(in, "name", ""))
	if err != nil {
		return registry.Output{}, err
	}
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		return registry.Output{}, fmt.Errorf("pdf-render: renderer pdftoppm not found")
	}
	files := make([]string, 0, len(pages))
	for _, page := range pages {
		prefix := filepath.Join(outDir, fmt.Sprintf("%s-%d", name, page))
		dest := prefix + "." + ext
		cmd := exec.CommandContext(ctx, "pdftoppm", imageFlag, "-r", strconv.Itoa(dpi), "-f", strconv.Itoa(page), "-l", strconv.Itoa(page), "-singlefile", path, prefix)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			msg := strings.TrimSpace(stderr.String())
			return registry.Output{}, fmt.Errorf("pdf-render: pdftoppm: %v: %s", err, msg)
		}
		if _, err := os.Stat(dest); err != nil {
			return registry.Output{}, fmt.Errorf("pdf-render: missing output %s", dest)
		}
		files = append(files, dest)
	}
	report := pdfRenderReport{
		Renderer: "pdftoppm",
		DPI:      dpi,
		Format:   formatName,
		Pages:    pages,
		Files:    files,
	}
	raw, err := json.Marshal(report)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{
		Stdout:      string(raw) + "\n",
		ContentType: "application/json",
		Meta: map[string]any{
			"renderer": report.Renderer,
			"dpi":      report.DPI,
			"format":   report.Format,
			"pages":    report.Pages,
			"files":    report.Files,
		},
	}, nil
}

func pdfRenderFormat(format string) (flag, ext, name string, err error) {
	switch format {
	case "":
		return "", "", "", fmt.Errorf("pdf-render: --format is required")
	case "png":
		return "-png", "png", "png", nil
	case "jpeg", "jpg":
		return "-jpeg", "jpg", "jpeg", nil
	default:
		return "", "", "", fmt.Errorf("pdf-render: unsupported format %q", format)
	}
}

func selectPDFPages(spec string, n int) ([]int, error) {
	if n < 1 {
		return nil, fmt.Errorf("pdf-render: pdf has no pages")
	}
	spec = strings.TrimSpace(spec)
	if spec == "" {
		pages := make([]int, n)
		for i := 1; i <= n; i++ {
			pages[i-1] = i
		}
		return pages, nil
	}
	var pages []int
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("pdf-render: invalid --pages %q", spec)
		}
		if fromText, toText, ok := strings.Cut(part, "-"); ok {
			from, err1 := strconv.Atoi(strings.TrimSpace(fromText))
			to, err2 := strconv.Atoi(strings.TrimSpace(toText))
			if err1 != nil || err2 != nil || from < 1 || to > n || from > to {
				return nil, fmt.Errorf("pdf-render: invalid --pages %q", spec)
			}
			for page := from; page <= to; page++ {
				pages = append(pages, page)
			}
			continue
		}
		page, err := strconv.Atoi(part)
		if err != nil || page < 1 || page > n {
			return nil, fmt.Errorf("pdf-render: invalid --pages %q", spec)
		}
		pages = append(pages, page)
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("pdf-render: invalid --pages %q", spec)
	}
	return pages, nil
}

func renderBaseName(path, name string) (string, error) {
	if strings.TrimSpace(name) == "" {
		name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	name = strings.TrimSpace(name)
	if name == "" || name != filepath.Base(name) || name == "." || name == ".." {
		return "", fmt.Errorf("pdf-render: invalid --name %q", name)
	}
	return name, nil
}
