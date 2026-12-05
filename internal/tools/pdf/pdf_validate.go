package pdf

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

type pdfWarning struct {
	Kind    string `json:"kind"`
	Message string `json:"message"`
}

type pdfHeaderReport struct {
	Present bool   `json:"present"`
	Version string `json:"version,omitempty"`
	Warning string `json:"warning,omitempty"`
}

type pdfPageTreeReport struct {
	OK      bool   `json:"ok"`
	Pages   int    `json:"pages"`
	Warning string `json:"warning,omitempty"`
}

type pdfParseReport struct {
	OK      bool   `json:"ok"`
	Warning string `json:"warning,omitempty"`
}

type pdfValidateReport struct {
	Valid    bool              `json:"valid"`
	Header   pdfHeaderReport   `json:"header"`
	PageTree pdfPageTreeReport `json:"page_tree"`
	Parse    pdfParseReport    `json:"parse"`
	Warnings []pdfWarning      `json:"warnings"`
}

func pdfValidate(ctx context.Context, in registry.Input) (registry.Output, error) {
	path := toolutil.Flag(in, "in", "")
	if path == "" && len(in.Args) > 0 {
		path = in.Args[0]
	}
	if path == "" {
		return registry.Output{}, fmt.Errorf("--in is required")
	}
	st, err := os.Stat(path)
	if err != nil {
		return registry.Output{}, err
	}
	if st.IsDir() {
		return registry.Output{}, fmt.Errorf("%s is a directory", path)
	}
	report := inspectPDF(ctx, path)
	raw, err := json.Marshal(report)
	if err != nil {
		return registry.Output{}, err
	}
	out := registry.Output{
		Stdout:      string(raw) + "\n",
		ContentType: "application/json",
		Meta: map[string]any{
			"valid":    report.Valid,
			"pages":    report.PageTree.Pages,
			"warnings": len(report.Warnings),
		},
	}
	if !report.Valid {
		return out, fmt.Errorf("pdf validation failed")
	}
	return out, nil
}

func inspectPDF(ctx context.Context, path string) pdfValidateReport {
	report := pdfValidateReport{
		Header:   pdfHeaderReport{Present: false},
		PageTree: pdfPageTreeReport{OK: true},
		Parse:    pdfParseReport{OK: true},
		Warnings: []pdfWarning{},
	}
	present, version := readPDFHeader(path)
	report.Header.Present = present
	report.Header.Version = version
	if !present {
		addPDFWarning(&report, "header", "missing %PDF- header")
		report.Header.Warning = "missing %PDF- header"
	} else if version == "" {
		addPDFWarning(&report, "header", "malformed PDF header")
		report.Header.Warning = "malformed PDF header"
	}

	conf := model.NewStatelessConfiguration()
	conf.Optimize = false
	conf.ValidationMode = model.ValidationRelaxed
	notices, err := api.ValidateFileWithReport(ctx, path, conf, nil)
	readFailed := err != nil && (strings.Contains(err.Error(), "read context") || strings.Contains(err.Error(), "validate: open"))
	if readFailed {
		markParse(&report, err.Error())
	}
	if err == nil || !readFailed {
		for _, notice := range notices.Notices() {
			msg := strings.TrimSpace(notice.Message)
			if msg == "" && notice.Cause != nil {
				msg = notice.Cause.Error()
			}
			if msg == "" {
				continue
			}
			kind := "parse"
			if notice.Phase == model.NoticePhaseValidate {
				if strings.Contains(strings.ToLower(msg), "page tree") {
					kind = "page_tree"
				} else {
					kind = "validate"
				}
			}
			addPDFWarning(&report, kind, msg)
		}
	}
	if err != nil && !readFailed {
		msg := err.Error()
		low := strings.ToLower(msg)
		if strings.Contains(low, "page tree") {
			report.PageTree.OK = false
			report.PageTree.Warning = msg
			addPDFWarning(&report, "page_tree", msg)
		} else {
			addPDFWarning(&report, "parse", msg)
			if strings.Contains(low, "header") {
				markParse(&report, msg)
			}
		}
	}
	if report.Parse.OK {
		n, countErr := api.PageCountFile(ctx, path)
		if countErr != nil {
			report.PageTree.OK = false
			report.PageTree.Pages = 0
			report.PageTree.Warning = countErr.Error()
			addPDFWarning(&report, "page_tree", countErr.Error())
		} else {
			report.PageTree.Pages = n
			if n < 1 {
				report.PageTree.OK = false
				report.PageTree.Warning = "page tree has no pages"
				addPDFWarning(&report, "page_tree", "page tree has no pages")
			}
		}
	}
	if !report.Parse.OK {
		report.PageTree.OK = false
		if report.PageTree.Warning == "" {
			report.PageTree.Warning = "page tree was not read"
			addPDFWarning(&report, "page_tree", "page tree was not read")
		}
	}
	headerOK := report.Header.Present && report.Header.Version != ""
	hardFail := err != nil
	report.Valid = headerOK && report.Parse.OK && report.PageTree.OK && !hardFail
	return report
}

func markParse(report *pdfValidateReport, msg string) {
	report.Parse.OK = false
	report.Parse.Warning = msg
	addPDFWarning(report, "parse", msg)
}

func addPDFWarning(report *pdfValidateReport, kind, message string) {
	report.Warnings = append(report.Warnings, pdfWarning{Kind: kind, Message: message})
}

func readPDFHeader(path string) (bool, string) {
	f, err := os.Open(path)
	if err != nil {
		return false, ""
	}
	defer f.Close()
	buf := make([]byte, 32)
	n, _ := f.Read(buf)
	if n == 0 {
		return false, ""
	}
	s := string(buf[:n])
	const prefix = "%PDF-"
	if !strings.HasPrefix(s, prefix) {
		return false, ""
	}
	rest := s[len(prefix):]
	end := 0
	dot := false
	for end < len(rest) {
		c := rest[end]
		if c >= '0' && c <= '9' {
			end++
			continue
		}
		if c == '.' && !dot {
			dot = true
			end++
			continue
		}
		break
	}
	version := rest[:end]
	if !dot || strings.HasPrefix(version, ".") || strings.HasSuffix(version, ".") {
		return true, ""
	}
	return true, version
}
