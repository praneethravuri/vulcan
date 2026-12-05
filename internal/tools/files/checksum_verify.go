package files

import (
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"os"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

type checksumFile struct {
	Path     string `json:"path"`
	Status   string `json:"status"`
	Expected string `json:"expected,omitempty"`
	Actual   string `json:"actual,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

type checksumReport struct {
	Algo     string         `json:"algo"`
	OK       bool           `json:"ok"`
	Matches  int            `json:"matches"`
	Missing  int            `json:"missing"`
	Failures int            `json:"failures"`
	Files    []checksumFile `json:"files"`
}

func checksumVerify(ctx context.Context, in registry.Input) (registry.Output, error) {
	algo, err := parseChecksumAlgo(toolutil.Flag(in, "algo", "sha256"))
	if err != nil {
		return registry.Output{}, err
	}
	raw, _, err := readInputBytes(in)
	if err != nil {
		return registry.Output{}, err
	}
	report, err := verifyManifest(string(raw), algo)
	if err != nil {
		return registry.Output{}, err
	}
	body, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return registry.Output{}, err
	}
	out := registry.Output{
		Stdout:      string(body) + "\n",
		ContentType: "application/json",
		Meta: map[string]any{
			"algo":     report.Algo,
			"ok":       report.OK,
			"matches":  report.Matches,
			"missing":  report.Missing,
			"failures": report.Failures,
			"files":    report.Files,
		},
	}
	if !report.OK {
		return out, fmt.Errorf("checksum verification failed")
	}
	return out, nil
}

func parseChecksumAlgo(raw string) (string, error) {
	algo := strings.ToLower(strings.TrimSpace(raw))
	switch algo {
	case "sha256", "sha512":
		return algo, nil
	default:
		return "", fmt.Errorf("unsupported algo %q (sha256|sha512)", raw)
	}
}

func verifyManifest(text, algo string) (checksumReport, error) {
	hexLen := 64
	if algo == "sha512" {
		hexLen = 128
	}
	report := checksumReport{Algo: algo, Files: []checksumFile{}}
	saw := false
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" || strings.HasPrefix(strings.TrimLeft(line, " \t"), "#") {
			continue
		}
		saw = true
		expected, path, ok := parseManifestLine(line, hexLen)
		if !ok {
			report.Failures++
			report.Files = append(report.Files, checksumFile{Path: line, Status: "failure", Reason: "bad-line"})
			continue
		}
		file := checkLocalFile(path, expected, algo)
		switch file.Status {
		case "match":
			report.Matches++
		case "missing":
			report.Missing++
		default:
			report.Failures++
		}
		report.Files = append(report.Files, file)
	}
	if !saw {
		return checksumReport{}, fmt.Errorf("manifest has no checksums")
	}
	report.OK = report.Missing == 0 && report.Failures == 0
	return report, nil
}

func parseManifestLine(line string, hexLen int) (expected, path string, ok bool) {
	if len(line) < hexLen+2 {
		return "", "", false
	}
	hexPart := line[:hexLen]
	if line[hexLen] != ' ' && line[hexLen] != '\t' {
		return "", "", false
	}
	if !isHexString(hexPart) {
		return "", "", false
	}
	rest := line[hexLen+1:]
	if rest == "" {
		return "", "", false
	}
	if rest[0] == ' ' || rest[0] == '*' {
		rest = rest[1:]
	}
	if rest == "" {
		return "", "", false
	}
	return strings.ToLower(hexPart), rest, true
}

func isHexString(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9', c >= 'a' && c <= 'f', c >= 'A' && c <= 'F':
		default:
			return false
		}
	}
	return true
}

func checkLocalFile(path, expected, algo string) checksumFile {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return checksumFile{Path: path, Status: "missing", Expected: expected}
		}
		return checksumFile{Path: path, Status: "failure", Expected: expected, Reason: "unreadable"}
	}
	actual := hashFileBytes(algo, b)
	file := checksumFile{Path: path, Status: "match", Expected: expected, Actual: actual}
	if actual != expected {
		file.Status = "failure"
		file.Reason = "mismatch"
	}
	return file
}

func hashFileBytes(algo string, b []byte) string {
	var h hash.Hash
	switch algo {
	case "sha512":
		h = sha512.New()
	default:
		h = sha256.New()
	}
	_, _ = h.Write(b)
	return hex.EncodeToString(h.Sum(nil))
}
