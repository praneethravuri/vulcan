package data

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

type jsonlIssue struct {
	Line  int    `json:"line"`
	Error string `json:"error"`
}

type jsonlReport struct {
	Valid   bool         `json:"valid"`
	Records int          `json:"records"`
	Errors  []jsonlIssue `json:"errors"`
}

type jsonlLine struct {
	number int
	text   string
}

func jsonlValidator(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	report, err := validateJSONL(s)
	if err != nil {
		return registry.Output{}, err
	}
	b, err := json.Marshal(report)
	if err != nil {
		return registry.Output{}, err
	}
	if !report.Valid {
		return registry.Output{}, fmt.Errorf("invalid jsonl\n%s", b)
	}
	return registry.Output{
		Stdout:      string(b) + "\n",
		ContentType: "application/json",
		Meta:        map[string]any{"valid": true, "records": report.Records},
	}, nil
}

func jsonlJSON(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	switch strings.ToLower(toolutil.Flag(in, "to", "json")) {
	case "json":
		out, err := jsonlToJSON(s)
		if err != nil {
			return registry.Output{}, err
		}
		return registry.Output{Stdout: out, ContentType: "application/json"}, nil
	case "jsonl":
		out, err := jsonToJSONL(s)
		if err != nil {
			return registry.Output{}, err
		}
		return registry.Output{Stdout: out, ContentType: "application/jsonl"}, nil
	default:
		return registry.Output{}, fmt.Errorf("--to must be json or jsonl")
	}
}

func validateJSONL(s string) (jsonlReport, error) {
	lines, err := scanJSONL(s)
	if err != nil {
		return jsonlReport{}, err
	}
	report := jsonlReport{Valid: true, Records: len(lines), Errors: []jsonlIssue{}}
	for _, line := range lines {
		if _, err := decodeJSONStrict(line.text); err != nil {
			report.Valid = false
			report.Errors = append(report.Errors, jsonlIssue{Line: line.number, Error: err.Error()})
		}
	}
	return report, nil
}

func jsonlToJSON(s string) (string, error) {
	lines, err := scanJSONL(s)
	if err != nil {
		return "", err
	}
	values := make([]any, 0, len(lines))
	for _, line := range lines {
		v, err := decodeJSONStrict(line.text)
		if err != nil {
			return "", fmt.Errorf("jsonl line %d: %w", line.number, err)
		}
		values = append(values, v)
	}
	b, err := marshalJSON(values)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func jsonToJSONL(s string) (string, error) {
	v, err := decodeJSONStrict(s)
	if err != nil {
		return "", err
	}
	items, ok := v.([]any)
	if !ok {
		return "", fmt.Errorf("jsonl-json requires a JSON array")
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	for _, item := range items {
		if err := enc.Encode(item); err != nil {
			return "", err
		}
	}
	return buf.String(), nil
}

func scanJSONL(s string) ([]jsonlLine, error) {
	sc := bufio.NewScanner(strings.NewReader(s))
	sc.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)
	var lines []jsonlLine
	n := 0
	for sc.Scan() {
		n++
		text := sc.Text()
		if strings.TrimSpace(text) == "" {
			continue
		}
		lines = append(lines, jsonlLine{number: n, text: text})
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read jsonl: %w", err)
	}
	return lines, nil
}
