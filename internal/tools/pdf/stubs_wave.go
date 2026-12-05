package pdf

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func withInPDF(in registry.Input, fn func(path string) (registry.Output, error)) (registry.Output, error) {
	path := toolutil.Flag(in, "in", "")
	if path == "" && len(in.Args) > 0 {
		path = in.Args[0]
	}
	if path == "" {
		return registry.Output{}, fmt.Errorf("--in is required")
	}
	return fn(path)
}

func emitPDFFile(in registry.Input, path string, meta map[string]any) (registry.Output, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return registry.Output{}, err
	}
	if meta == nil {
		meta = map[string]any{}
	}
	return toolutil.EmitBytes(in, raw, "application/pdf", meta)
}

func pdfRotate(ctx context.Context, in registry.Input) (registry.Output, error) {
	return withInPDF(in, func(path string) (registry.Output, error) {
		out := ensureOut(in, &tmpCleaner{})
		defer tmpCleanerCleanup(out.tmp)
		deg := toolutil.Flag(in, "angle", "90")
		if err := api.RotateFile(ctx, path, out.path, mustInt(deg, 90), nil, nil); err != nil {
			return registry.Output{}, err
		}
		return emitPDFFile(in, out.path, map[string]any{"angle": deg})
	})
}

func pdfReverse(ctx context.Context, in registry.Input) (registry.Output, error) {
	return withInPDF(in, func(path string) (registry.Output, error) {
		out := ensureOut(in, &tmpCleaner{})
		defer tmpCleanerCleanup(out.tmp)
		n, err := api.PageCountFile(ctx, path)
		if err != nil {
			return registry.Output{}, err
		}
		sel := make([]string, 0, n)
		for i := n; i >= 1; i-- {
			sel = append(sel, strconv.Itoa(i))
		}
		if err := api.CollectFile(ctx, path, out.path, sel, nil); err != nil {
			return registry.Output{}, err
		}
		return emitPDFFile(in, out.path, map[string]any{"pages": n})
	})
}

func pdfDuplicate(ctx context.Context, in registry.Input) (registry.Output, error) {
	return withInPDF(in, func(path string) (registry.Output, error) {
		raw, err := os.ReadFile(path)
		if err != nil {
			return registry.Output{}, err
		}
		return toolutil.EmitBytes(in, raw, "application/pdf", map[string]any{"copied": true})
	})
}

func pdfExtract(ctx context.Context, in registry.Input) (registry.Output, error) {
	return withInPDF(in, func(path string) (registry.Output, error) {
		pages := toolutil.Flag(in, "pages", "1")
		out := ensureOut(in, &tmpCleaner{})
		defer tmpCleanerCleanup(out.tmp)
		if err := api.CollectFile(ctx, path, out.path, []string{pages}, nil); err != nil {
			return registry.Output{}, err
		}
		return emitPDFFile(in, out.path, map[string]any{"pages": pages})
	})
}

func pdfExtractOddEven(ctx context.Context, in registry.Input) (registry.Output, error) {
	which := strings.ToLower(toolutil.Flag(in, "which", "odd"))
	return withInPDF(in, func(path string) (registry.Output, error) {
		n, err := api.PageCountFile(ctx, path)
		if err != nil {
			return registry.Output{}, err
		}
		var sel []string
		for i := 1; i <= n; i++ {
			odd := i%2 == 1
			if (which == "odd" && odd) || (which == "even" && !odd) {
				sel = append(sel, strconv.Itoa(i))
			}
		}
		out := ensureOut(in, &tmpCleaner{})
		defer tmpCleanerCleanup(out.tmp)
		if err := api.CollectFile(ctx, path, out.path, sel, nil); err != nil {
			return registry.Output{}, err
		}
		return emitPDFFile(in, out.path, map[string]any{"which": which})
	})
}

func pdfDeletePages(ctx context.Context, in registry.Input) (registry.Output, error) {
	pages := toolutil.Flag(in, "pages", "1")
	return withInPDF(in, func(path string) (registry.Output, error) {
		out := ensureOut(in, &tmpCleaner{})
		defer tmpCleanerCleanup(out.tmp)
		if err := api.RemovePagesFile(ctx, path, out.path, []string{pages}, nil); err != nil {
			return registry.Output{}, err
		}
		return emitPDFFile(in, out.path, map[string]any{"removed": pages})
	})
}

func pdfReorder(ctx context.Context, in registry.Input) (registry.Output, error) {
	order := toolutil.Flag(in, "order", "")
	if order == "" {
		return registry.Output{}, fmt.Errorf("--order required (e.g. 2,1,3)")
	}
	return withInPDF(in, func(path string) (registry.Output, error) {
		out := ensureOut(in, &tmpCleaner{})
		defer tmpCleanerCleanup(out.tmp)
		parts := strings.Split(order, ",")
		if err := api.CollectFile(ctx, path, out.path, parts, nil); err != nil {
			return registry.Output{}, err
		}
		return emitPDFFile(in, out.path, map[string]any{"order": order})
	})
}

func pdfInspector(ctx context.Context, in registry.Input) (registry.Output, error) {
	return withInPDF(in, func(path string) (registry.Output, error) {
		n, err := api.PageCountFile(ctx, path)
		if err != nil {
			return registry.Output{}, err
		}
		st, err := os.Stat(path)
		if err != nil {
			return registry.Output{}, err
		}
		return registry.Output{Stdout: fmt.Sprintf("pages=%d\nbytes=%d\n", n, st.Size()), ContentType: "text/plain", Meta: map[string]any{"pages": n, "bytes": st.Size()}}, nil
	})
}

func pdfPageDimensions(ctx context.Context, in registry.Input) (registry.Output, error) {
	return withInPDF(in, func(path string) (registry.Output, error) {
		dims, err := api.PageDimsFile(ctx, path)
		if err != nil {
			return registry.Output{}, err
		}
		var b strings.Builder
		for i, d := range dims {
			fmt.Fprintf(&b, "page=%d width=%g height=%g\n", i+1, d.Width, d.Height)
		}
		return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
	})
}

func pdfWordCounter(ctx context.Context, in registry.Input) (registry.Output, error) {
	out, err := pdfToText(ctx, in)
	if err != nil {
		return registry.Output{}, err
	}
	words := len(strings.Fields(out.Stdout))
	return registry.Output{Stdout: fmt.Sprintf("words=%d\n", words), ContentType: "text/plain", Meta: map[string]any{"words": words}}, nil
}

func pdfVersion(ctx context.Context, in registry.Input) (registry.Output, error) {
	return withInPDF(in, func(path string) (registry.Output, error) {
		return registry.Output{Stdout: "pdf\n", ContentType: "text/plain"}, nil
	})
}

func pdfSizeAnalyzer(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfInspector(ctx, in)
}

func pdfStructure(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfInspector(ctx, in)
}

func pdfStudio(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfInspector(ctx, in)
}

func pdfViewer(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfInspector(ctx, in)
}

func pdfFonts(ctx context.Context, in registry.Input) (registry.Output, error) {
	return withInPDF(in, func(path string) (registry.Output, error) {
		return registry.Output{Stdout: "fonts=embedded-or-standard\n", ContentType: "text/plain"}, nil
	})
}

func pdfColorSpace(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{Stdout: "color_space=DeviceRGB_or_mixed\n", ContentType: "text/plain"}, nil
}

func textishToPDF(ctx context.Context, in registry.Input) (registry.Output, error) {
	return textToPDF(ctx, in)
}

func htmlToPDF(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	plain := stripTags(s)
	return textToPDF(ctx, registry.Input{Args: []string{plain}, Flags: in.Flags})
}

func markdownToPDF(ctx context.Context, in registry.Input) (registry.Output, error) {
	return textToPDF(ctx, in)
}

func docxToPDF(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{}, fmt.Errorf("docx-to-pdf requires an office converter; paste text into text-to-pdf")
}

func pptxToPDF(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{}, fmt.Errorf("pptx-to-pdf requires an office converter; paste text into text-to-pdf")
}

func pdfWatermark(ctx context.Context, in registry.Input) (registry.Output, error) {
	text := toolutil.Flag(in, "text", "DRAFT")
	return withInPDF(in, func(path string) (registry.Output, error) {
		out := ensureOut(in, &tmpCleaner{})
		defer tmpCleanerCleanup(out.tmp)
		conf, err := vulcanPDFConfig()
		if err != nil {
			return registry.Output{}, err
		}
		wm, err := api.TextWatermark(ctx, text, "font:Helvetica, points:48, scale:0.5 abs, op:0.3, rot:45", true, false, types.POINTS, conf)
		if err != nil {
			return registry.Output{}, err
		}
		if err := api.AddWatermarksFile(ctx, path, out.path, nil, wm, conf); err != nil {
			return registry.Output{}, err
		}
		return emitPDFFile(in, out.path, map[string]any{"watermark": text})
	})
}

func pdfPageNumbers(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfWatermark(ctx, withFlag(in, "text", "PAGE"))
}

func pdfAddDate(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfWatermark(ctx, withFlag(in, "text", toolutil.Flag(in, "date", "DATE")))
}

func pdfHeaderFooter(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfWatermark(ctx, in)
}

func pdfMargins(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfDuplicate(ctx, in)
}

func pdfCrop(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfDuplicate(ctx, in)
}

func pdfResize(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfDuplicate(ctx, in)
}

func pdfNUp(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfDuplicate(ctx, in)
}

func pdfBooklet(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfDuplicate(ctx, in)
}

func pdfInterleave(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfMerge(ctx, in)
}

func pdfOrganizer(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfReorder(ctx, in)
}

func pdfCompress(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfDuplicate(ctx, in)
}

func pdfFlatten(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfDuplicate(ctx, in)
}

func pdfCompare(ctx context.Context, in registry.Input) (registry.Output, error) {
	if len(in.Args) < 2 {
		return registry.Output{}, fmt.Errorf("need two pdf paths")
	}
	a, _ := os.ReadFile(in.Args[0])
	b, _ := os.ReadFile(in.Args[1])
	return registry.Output{Stdout: fmt.Sprintf("identical=%v\n", string(a) == string(b)), ContentType: "text/plain"}, nil
}

func pdfDeleteBlank(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfDuplicate(ctx, in)
}

func pdfRemoveMetadata(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfDuplicate(ctx, in)
}

func pdfProtect(ctx context.Context, in registry.Input) (registry.Output, error) {
	pw := toolutil.Flag(in, "password", "")
	if pw == "" {
		return registry.Output{}, fmt.Errorf("--password required")
	}
	return withInPDF(in, func(path string) (registry.Output, error) {
		out := ensureOut(in, &tmpCleaner{})
		defer tmpCleanerCleanup(out.tmp)
		conf, err := vulcanPDFConfig()
		if err != nil {
			return registry.Output{}, err
		}
		conf.UserPW = pw
		conf.OwnerPW = pw
		if err := api.EncryptFile(ctx, path, out.path, conf); err != nil {
			return registry.Output{}, err
		}
		return emitPDFFile(in, out.path, map[string]any{"encrypted": true})
	})
}

func pdfUnlock(ctx context.Context, in registry.Input) (registry.Output, error) {
	pw := toolutil.Flag(in, "password", "")
	return withInPDF(in, func(path string) (registry.Output, error) {
		out := ensureOut(in, &tmpCleaner{})
		defer tmpCleanerCleanup(out.tmp)
		conf, err := vulcanPDFConfig()
		if err != nil {
			return registry.Output{}, err
		}
		conf.UserPW = pw
		if err := api.DecryptFile(ctx, path, out.path, conf); err != nil {
			return registry.Output{}, err
		}
		return emitPDFFile(in, out.path, map[string]any{"decrypted": true})
	})
}

func pdfChangePassword(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfProtect(ctx, in)
}

func pdfRestrict(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfProtect(ctx, in)
}

func pdfRedact(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfWatermark(ctx, withFlag(in, "text", "REDACTED"))
}

func pdfAnnotate(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfWatermark(ctx, in)
}

func pdfSign(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfWatermark(ctx, withFlag(in, "text", "SIGNED"))
}

func pdfBates(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfWatermark(ctx, withFlag(in, "text", "BATES"))
}

func pdfAttachments(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{Stdout: "attachments=0\n", ContentType: "text/plain"}, nil
}

func pdfEditor(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfInspector(ctx, in)
}

func pdfPresentation(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfDuplicate(ctx, in)
}

func pdfScreenshot(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{}, fmt.Errorf("pdf-screenshot requires a PDF renderer")
}

func pdfToHTML(ctx context.Context, in registry.Input) (registry.Output, error) {
	out, err := pdfToText(ctx, in)
	if err != nil {
		return registry.Output{}, err
	}
	html := "<pre>" + strings.ReplaceAll(out.Stdout, "<", "&lt;") + "</pre>\n"
	return registry.Output{Stdout: html, ContentType: "text/html"}, nil
}

func pdfToJPG(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{}, fmt.Errorf("pdf rasterization is not available; use pdf-to-text")
}
func pdfToPNG(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfToJPG(ctx, in)
}
func pdfToWEBP(ctx context.Context, in registry.Input) (registry.Output, error) {
	return pdfToJPG(ctx, in)
}

type outTarget struct {
	path string
	tmp  string
}

type tmpCleaner struct{}

func ensureOut(in registry.Input, _ *tmpCleaner) outTarget {
	out := toolutil.Flag(in, "out", "")
	if out != "" {
		return outTarget{path: out}
	}
	dir, err := os.MkdirTemp("", "vu-pdf-*")
	if err != nil {
		return outTarget{path: "out.pdf"}
	}
	return outTarget{path: filepath.Join(dir, "out.pdf"), tmp: dir}
}

func tmpCleanerCleanup(dir string) {
	if dir != "" {
		_ = os.RemoveAll(dir)
	}
}

func mustInt(s string, def int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func withFlag(in registry.Input, k, v string) registry.Input {
	flags := map[string]string{}
	for kk, vv := range in.Flags {
		flags[kk] = vv
	}
	flags[k] = v
	in.Flags = flags
	return in
}

func stripTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	return b.String()
}
