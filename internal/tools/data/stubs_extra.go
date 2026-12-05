package data

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func csvToTSV(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	r := csv.NewReader(strings.NewReader(s))
	rows, err := r.ReadAll()
	if err != nil {
		return registry.Output{}, err
	}
	var b strings.Builder
	w := csv.NewWriter(&b)
	w.Comma = '\t'
	_ = w.WriteAll(rows)
	w.Flush()
	return registry.Output{Stdout: b.String(), ContentType: "text/tab-separated-values"}, nil
}

func tsvToCSV(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	r := csv.NewReader(strings.NewReader(s))
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		return registry.Output{}, err
	}
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.WriteAll(rows)
	w.Flush()
	return registry.Output{Stdout: b.String(), ContentType: "text/csv"}, nil
}

func csvDelimiterConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	from := rune(toolutil.Flag(in, "from", ",")[0])
	to := rune(toolutil.Flag(in, "to", "\t")[0])
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	r := csv.NewReader(strings.NewReader(s))
	r.Comma = from
	rows, err := r.ReadAll()
	if err != nil {
		return registry.Output{}, err
	}
	var b strings.Builder
	w := csv.NewWriter(&b)
	w.Comma = to
	_ = w.WriteAll(rows)
	w.Flush()
	return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
}

func csvFormatter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	r := csv.NewReader(strings.NewReader(s))
	rows, err := r.ReadAll()
	if err != nil {
		return registry.Output{}, err
	}
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.WriteAll(rows)
	w.Flush()
	return registry.Output{Stdout: b.String(), ContentType: "text/csv"}, nil
}

func csvValidator(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	r := csv.NewReader(strings.NewReader(s))
	rows, err := r.ReadAll()
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: fmt.Sprintf("valid\nrows=%d\n", len(rows)), ContentType: "text/plain", Meta: map[string]any{"rows": len(rows), "valid": true}}, nil
}

func csvCleaner(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	r := csv.NewReader(strings.NewReader(s))
	rows, err := r.ReadAll()
	if err != nil {
		return registry.Output{}, err
	}
	out := make([][]string, 0, len(rows))
	for _, row := range rows {
		empty := true
		for i, c := range row {
			row[i] = strings.TrimSpace(c)
			if row[i] != "" {
				empty = false
			}
		}
		if !empty {
			out = append(out, row)
		}
	}
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.WriteAll(out)
	w.Flush()
	return registry.Output{Stdout: b.String(), ContentType: "text/csv"}, nil
}

func csvDuplicates(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	r := csv.NewReader(strings.NewReader(s))
	rows, err := r.ReadAll()
	if err != nil {
		return registry.Output{}, err
	}
	seen := map[string]struct{}{}
	var out [][]string
	for _, row := range rows {
		key := strings.Join(row, "\x00")
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, row)
	}
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.WriteAll(out)
	w.Flush()
	return registry.Output{Stdout: b.String(), ContentType: "text/csv"}, nil
}

func csvMissing(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	r := csv.NewReader(strings.NewReader(s))
	rows, err := r.ReadAll()
	if err != nil {
		return registry.Output{}, err
	}
	var lines []string
	for i, row := range rows {
		for j, c := range row {
			if strings.TrimSpace(c) == "" {
				lines = append(lines, fmt.Sprintf("row=%d col=%d", i+1, j+1))
			}
		}
	}
	out := strings.Join(lines, "\n")
	if out != "" {
		out += "\n"
	}
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"missing": len(lines)}}, nil
}

func csvAnalyzer(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	r := csv.NewReader(strings.NewReader(s))
	rows, err := r.ReadAll()
	if err != nil {
		return registry.Output{}, err
	}
	cols := 0
	if len(rows) > 0 {
		cols = len(rows[0])
	}
	return registry.Output{Stdout: fmt.Sprintf("rows=%d\ncols=%d\n", len(rows), cols), ContentType: "text/plain", Meta: map[string]any{"rows": len(rows), "cols": cols}}, nil
}

func csvChart(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	r := csv.NewReader(strings.NewReader(s))
	rows, err := r.ReadAll()
	if err != nil {
		return registry.Output{}, err
	}
	var b strings.Builder
	for i, row := range rows {
		if i == 0 && toolutil.Flag(in, "header", "true") == "true" {
			continue
		}
		if len(row) < 2 {
			continue
		}
		label := row[0]
		n, _ := strconv.ParseFloat(row[1], 64)
		fmt.Fprintf(&b, "%s | %s\n", label, strings.Repeat("#", int(math.Max(0, n))))
	}
	return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
}

func csvStudio(ctx context.Context, in registry.Input) (registry.Output, error) {
	return csvFormatter(ctx, in)
}

func csvMergeColumns(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	sep := toolutil.Flag(in, "sep", " ")
	a, _ := strconv.Atoi(toolutil.Flag(in, "a", "1"))
	b, _ := strconv.Atoi(toolutil.Flag(in, "b", "2"))
	r := csv.NewReader(strings.NewReader(s))
	rows, err := r.ReadAll()
	if err != nil {
		return registry.Output{}, err
	}
	for i, row := range rows {
		if a-1 >= len(row) || b-1 >= len(row) {
			continue
		}
		rows[i] = append(row, row[a-1]+sep+row[b-1])
	}
	var buf strings.Builder
	w := csv.NewWriter(&buf)
	_ = w.WriteAll(rows)
	w.Flush()
	return registry.Output{Stdout: buf.String(), ContentType: "text/csv"}, nil
}

func csvSplitColumn(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	col, _ := strconv.Atoi(toolutil.Flag(in, "column", "1"))
	sep := toolutil.Flag(in, "sep", " ")
	r := csv.NewReader(strings.NewReader(s))
	rows, err := r.ReadAll()
	if err != nil {
		return registry.Output{}, err
	}
	for i, row := range rows {
		if col-1 >= len(row) {
			continue
		}
		parts := strings.SplitN(row[col-1], sep, 2)
		row[col-1] = parts[0]
		if len(parts) > 1 {
			row = append(row, parts[1])
		}
		rows[i] = row
	}
	var buf strings.Builder
	w := csv.NewWriter(&buf)
	_ = w.WriteAll(rows)
	w.Flush()
	return registry.Output{Stdout: buf.String(), ContentType: "text/csv"}, nil
}

func csvSortFilter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	r := csv.NewReader(strings.NewReader(s))
	rows, err := r.ReadAll()
	if err != nil {
		return registry.Output{}, err
	}
	col, _ := strconv.Atoi(toolutil.Flag(in, "column", "1"))
	contains := toolutil.Flag(in, "contains", "")
	var body [][]string
	var header []string
	if len(rows) > 0 && toolutil.Flag(in, "header", "true") == "true" {
		header = rows[0]
		body = rows[1:]
	} else {
		body = rows
	}
	if contains != "" {
		filtered := body[:0]
		for _, row := range body {
			if col-1 < len(row) && strings.Contains(row[col-1], contains) {
				filtered = append(filtered, row)
			}
		}
		body = filtered
	}
	sort.Slice(body, func(i, j int) bool {
		if col-1 >= len(body[i]) || col-1 >= len(body[j]) {
			return false
		}
		return body[i][col-1] < body[j][col-1]
	})
	outRows := body
	if header != nil {
		outRows = append([][]string{header}, body...)
	}
	var buf strings.Builder
	w := csv.NewWriter(&buf)
	_ = w.WriteAll(outRows)
	w.Flush()
	return registry.Output{Stdout: buf.String(), ContentType: "text/csv"}, nil
}

func csvToSQL(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	table := toolutil.Flag(in, "table", "data")
	r := csv.NewReader(strings.NewReader(s))
	rows, err := r.ReadAll()
	if err != nil || len(rows) < 2 {
		return registry.Output{}, fmt.Errorf("need header + rows")
	}
	cols := rows[0]
	var b strings.Builder
	for _, row := range rows[1:] {
		vals := make([]string, len(row))
		for i, c := range row {
			vals[i] = "'" + strings.ReplaceAll(c, "'", "''") + "'"
		}
		fmt.Fprintf(&b, "INSERT INTO %s (%s) VALUES (%s);\n", table, strings.Join(cols, ", "), strings.Join(vals, ", "))
	}
	return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
}

func jsonToCSV(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var rows []map[string]any
	if err := json.Unmarshal([]byte(s), &rows); err != nil {
		return registry.Output{}, err
	}
	if len(rows) == 0 {
		return registry.Output{Stdout: "", ContentType: "text/csv"}, nil
	}
	keys := make([]string, 0, len(rows[0]))
	for k := range rows[0] {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var buf strings.Builder
	w := csv.NewWriter(&buf)
	_ = w.Write(keys)
	for _, row := range rows {
		rec := make([]string, len(keys))
		for i, k := range keys {
			rec[i] = fmt.Sprint(row[k])
		}
		_ = w.Write(rec)
	}
	w.Flush()
	return registry.Output{Stdout: buf.String(), ContentType: "text/csv"}, nil
}

func jsonToSQL(ctx context.Context, in registry.Input) (registry.Output, error) {
	out, err := jsonToCSV(ctx, in)
	if err != nil {
		return registry.Output{}, err
	}
	return csvToSQL(ctx, registry.Input{Args: []string{out.Stdout}, Flags: in.Flags})
}

func jsonToTypescript(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: "export type Generated = " + tsType(v, 0) + ";\n", ContentType: "text/plain"}, nil
}

func tsType(v any, depth int) string {
	switch t := v.(type) {
	case map[string]any:
		if len(t) == 0 {
			return "Record<string, unknown>"
		}
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var b strings.Builder
		b.WriteString("{\n")
		for _, k := range keys {
			b.WriteString(strings.Repeat("  ", depth+1))
			fmt.Fprintf(&b, "%s: %s;\n", k, tsType(t[k], depth+1))
		}
		b.WriteString(strings.Repeat("  ", depth) + "}")
		return b.String()
	case []any:
		if len(t) == 0 {
			return "unknown[]"
		}
		return tsType(t[0], depth) + "[]"
	case float64:
		return "number"
	case bool:
		return "boolean"
	case string:
		return "string"
	case nil:
		return "null"
	default:
		return "unknown"
	}
}

func jsonEscape(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	b, _ := json.Marshal(s)
	return registry.Output{Stdout: string(b), ContentType: "application/json"}, nil
}

func jsonUnescape(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var out string
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: out, ContentType: "text/plain"}, nil
}

func jsonSortKeys(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return registry.Output{}, err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json"}, nil
}

func jsonFlatten(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return registry.Output{}, err
	}
	flat := map[string]any{}
	flatten("", v, flat)
	b, _ := json.MarshalIndent(flat, "", "  ")
	return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json"}, nil
}

func flatten(prefix string, v any, out map[string]any) {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			key := k
			if prefix != "" {
				key = prefix + "." + k
			}
			flatten(key, val, out)
		}
	default:
		out[prefix] = v
	}
}

func jsonUnflatten(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var flat map[string]any
	if err := json.Unmarshal([]byte(s), &flat); err != nil {
		return registry.Output{}, err
	}
	root := map[string]any{}
	for k, v := range flat {
		parts := strings.Split(k, ".")
		cur := root
		for i, p := range parts {
			if i == len(parts)-1 {
				cur[p] = v
				break
			}
			next, ok := cur[p].(map[string]any)
			if !ok {
				next = map[string]any{}
				cur[p] = next
			}
			cur = next
		}
	}
	b, _ := json.MarshalIndent(root, "", "  ")
	return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json"}, nil
}

func jsonPath(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	path := toolutil.Flag(in, "path", "")
	if path == "" {
		return registry.Output{}, fmt.Errorf("--path required")
	}
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return registry.Output{}, err
	}
	cur := v
	for _, p := range strings.Split(strings.TrimPrefix(path, "$."), ".") {
		if p == "" || p == "$" {
			continue
		}
		m, ok := cur.(map[string]any)
		if !ok {
			return registry.Output{}, fmt.Errorf("path miss at %s", p)
		}
		cur, ok = m[p]
		if !ok {
			return registry.Output{}, fmt.Errorf("missing key %s", p)
		}
	}
	b, _ := json.MarshalIndent(cur, "", "  ")
	return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json"}, nil
}

func jsonSchema(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return registry.Output{}, err
	}
	schema := map[string]any{"type": jsonType(v)}
	b, _ := json.MarshalIndent(schema, "", "  ")
	return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json"}, nil
}

func jsonType(v any) string {
	switch v.(type) {
	case map[string]any:
		return "object"
	case []any:
		return "array"
	case float64:
		return "number"
	case bool:
		return "boolean"
	case string:
		return "string"
	case nil:
		return "null"
	default:
		return "unknown"
	}
}

func jsonViewer(ctx context.Context, in registry.Input) (registry.Output, error) {
	return jsonFormatter(ctx, in)
}

func jsonStudio(ctx context.Context, in registry.Input) (registry.Output, error) {
	return jsonFormatter(ctx, in)
}

func mockCSV(ctx context.Context, in registry.Input) (registry.Output, error) {
	n, _ := strconv.Atoi(toolutil.Flag(in, "rows", "3"))
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"id", "name", "value"})
	for i := 1; i <= n; i++ {
		_ = w.Write([]string{strconv.Itoa(i), fmt.Sprintf("item-%d", i), strconv.Itoa(i * 10)})
	}
	w.Flush()
	return registry.Output{Stdout: b.String(), ContentType: "text/csv"}, nil
}

func mockDataGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	n, _ := strconv.Atoi(toolutil.Flag(in, "count", "3"))
	items := make([]map[string]any, 0, n)
	for i := 1; i <= n; i++ {
		items = append(items, map[string]any{"id": i, "name": fmt.Sprintf("item-%d", i)})
	}
	b, _ := json.MarshalIndent(items, "", "  ")
	return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json"}, nil
}

func statisticsCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	nums, err := readNums(in)
	if err != nil {
		return registry.Output{}, err
	}
	sum := 0.0
	for _, n := range nums {
		sum += n
	}
	mean := sum / float64(len(nums))
	var variance float64
	for _, n := range nums {
		d := n - mean
		variance += d * d
	}
	variance /= float64(len(nums))
	return registry.Output{
		Stdout:      fmt.Sprintf("count=%d\nsum=%g\nmean=%g\nvariance=%g\nstddev=%g\n", len(nums), sum, mean, variance, math.Sqrt(variance)),
		ContentType: "text/plain",
		Meta:        map[string]any{"mean": mean, "stddev": math.Sqrt(variance)},
	}, nil
}

func standardDeviation(ctx context.Context, in registry.Input) (registry.Output, error) {
	out, err := statisticsCalculator(ctx, in)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: fmt.Sprintf("stddev=%v\n", out.Meta["stddev"]), ContentType: "text/plain", Meta: out.Meta}, nil
}

func percentileCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	nums, err := readNums(in)
	if err != nil {
		return registry.Output{}, err
	}
	p, _ := strconv.ParseFloat(toolutil.Flag(in, "p", "50"), 64)
	sort.Float64s(nums)
	if p <= 0 {
		return registry.Output{Stdout: fmt.Sprintf("%g\n", nums[0]), ContentType: "text/plain"}, nil
	}
	if p >= 100 {
		return registry.Output{Stdout: fmt.Sprintf("%g\n", nums[len(nums)-1]), ContentType: "text/plain"}, nil
	}
	idx := p / 100 * float64(len(nums)-1)
	lo := int(math.Floor(idx))
	hi := int(math.Ceil(idx))
	if lo == hi {
		return registry.Output{Stdout: fmt.Sprintf("%g\n", nums[lo]), ContentType: "text/plain"}, nil
	}
	frac := idx - float64(lo)
	val := nums[lo]*(1-frac) + nums[hi]*frac
	return registry.Output{Stdout: fmt.Sprintf("%g\n", val), ContentType: "text/plain", Meta: map[string]any{"percentile": p, "value": val}}, nil
}

func readNums(in registry.Input) ([]float64, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return nil, err
	}
	fields := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' })
	if len(fields) == 0 {
		return nil, fmt.Errorf("no numbers")
	}
	out := make([]float64, 0, len(fields))
	for _, f := range fields {
		n, err := strconv.ParseFloat(f, 64)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}
