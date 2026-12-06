package data_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/data"
)

func TestJSONValidatorRejectsTrailingGarbage(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("json-validator")
	_, err := tool.Run(context.Background(), registry.Input{
		Args: []string{`{"a":1} trailing`},
	})
	if err == nil {
		t.Fatal("expected trailing garbage error")
	}
}

func TestJSONToolsRejectTrailingData(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	cases := []struct {
		tool  string
		input string
		flags map[string]string
	}{
		{tool: "json-validator", input: `{}]`},
		{tool: "json-validator", input: `{}}`},
		{tool: "json-validator", input: "{}\u00a0"},
		{tool: "json-formatter", input: `{}]`, flags: map[string]string{"indent": "0"}},
		{tool: "json-formatter", input: `{}}`, flags: map[string]string{"indent": "0"}},
		{tool: "yaml-json", input: `{}]`, flags: map[string]string{"to": "yaml"}},
		{tool: "yaml-json", input: `{}}`, flags: map[string]string{"to": "yaml"}},
	}
	for _, tc := range cases {
		t.Run(tc.tool+"/"+tc.input, func(t *testing.T) {
			tool, _ := reg.Get(tc.tool)
			_, err := tool.Run(context.Background(), registry.Input{
				Args:  []string{tc.input},
				Flags: tc.flags,
			})
			if err == nil {
				t.Fatal("expected trailing data error")
			}
		})
	}
}

func TestJSONFormatterPreservesLargeInt(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("json-formatter")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`9007199254740993`},
		Flags: map[string]string{"indent": "0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "9007199254740993") {
		t.Fatalf("lost precision: %q", out.Stdout)
	}
}

func TestJSONTransformsPreserveNumbers(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	cases := []struct {
		tool  string
		input string
		want  string
	}{
		{tool: "json-sort-keys", input: `{"z":1.00,"id":9007199254740993}`, want: "{\n  \"id\": 9007199254740993,\n  \"z\": 1.00\n}\n"},
		{tool: "json-flatten", input: `{"row":{"id":9007199254740993}}`, want: "{\n  \"row.id\": 9007199254740993\n}\n"},
		{tool: "json-unflatten", input: `{"row.id":9007199254740993}`, want: "{\n  \"row\": {\n    \"id\": 9007199254740993\n  }\n}\n"},
		{tool: "json-to-csv", input: `[{"id":9007199254740993,"rate":1.00}]`, want: "id,rate\n9007199254740993,1.00\n"},
		{tool: "json-to-sql", input: `[{"id":9007199254740993}]`, want: "INSERT INTO \"data\" (\"id\") VALUES (9007199254740993);\n"},
		{tool: "json-to-typescript", input: `{"value":1e400}`, want: "export type Generated = {\n  value: number;\n};\n"},
	}
	for _, tc := range cases {
		t.Run(tc.tool, func(t *testing.T) {
			tool, ok := reg.Get(tc.tool)
			if !ok {
				t.Fatalf("tool %q missing from catalog", tc.tool)
			}
			out, err := tool.Run(context.Background(), registry.Input{Stdin: strings.NewReader(tc.input)})
			if err != nil {
				t.Fatal(err)
			}
			if out.Stdout != tc.want {
				t.Fatalf("stdout = %q, want %q", out.Stdout, tc.want)
			}
		})
	}
}

func TestJSONToSQL(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("json-to-sql")
	cases := []struct {
		name  string
		input string
		table string
		want  string
	}{
		{
			name:  "includes later columns and fills missing values with null",
			input: `[{"a":1},{"a":2,"b":3},{"b":null}]`,
			want: `INSERT INTO "data" ("a", "b") VALUES (1, NULL);` + "\n" +
				`INSERT INTO "data" ("a", "b") VALUES (2, 3);` + "\n" +
				`INSERT INTO "data" ("a", "b") VALUES (NULL, NULL);` + "\n",
		},
		{
			name:  "quotes identifiers and preserves SQL value types",
			input: `[{"select":"O'Neil","active":true,"double\"quote":false,"rate":1.00,"code":"001","small":1e-60,"empty":""}]`,
			table: `sales"2026`,
			want:  `INSERT INTO "sales""2026" ("active", "code", "double""quote", "empty", "rate", "select", "small") VALUES (TRUE, '001', FALSE, '', 1.00, 'O''Neil', 1e-60);` + "\n",
		},
		{
			name:  "keeps empty objects and encodes nested values as JSON text",
			input: `[{}, {"payload":{"words":["it's",9007199254740993],"z":false},"list":[null]}]`,
			want: `INSERT INTO "data" ("list", "payload") VALUES (NULL, NULL);` + "\n" +
				`INSERT INTO "data" ("list", "payload") VALUES ('[null]', '{"words":["it''s",9007199254740993],"z":false}');` + "\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := tool.Run(context.Background(), registry.Input{
				Args:  []string{tc.input},
				Flags: map[string]string{"table": tc.table},
			})
			if err != nil {
				t.Fatal(err)
			}
			if out.Stdout != tc.want || out.ContentType != "text/plain" {
				t.Fatalf("output = %+v, want text/plain with stdout %q", out, tc.want)
			}
		})
	}
}

func TestJSONToSQLRejectsInvalidRows(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("json-to-sql")
	for _, input := range []string{`[]`, `null`, `[{}]`, `{}`, `[{"a":1},null]`, `[{"a":1},2]`, `[{"a":1}] []`} {
		t.Run(input, func(t *testing.T) {
			out, err := tool.Run(context.Background(), registry.Input{Args: []string{input}})
			if err == nil || out.Stdout != "" {
				t.Fatalf("stdout = %q, err = %v, want an error and no SQL", out.Stdout, err)
			}
		})
	}
}

func TestCSVToJSONRejectsDuplicateHeaders(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("csv-to-json")
	_, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader("a,a\nfirst,second\n"),
	})
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("err=%v", err)
	}
}

func TestYAMLJSONRejectsMultiDocument(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("yaml-json")
	_, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader("a: 1\n---\nb: 2\n"),
		Flags: map[string]string{"to": "json"},
	})
	if err == nil || !strings.Contains(err.Error(), "multi-document") {
		t.Fatalf("err=%v", err)
	}
}

func TestYAMLJSONPreservesLargeInt(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("yaml-json")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`{"x":9007199254740993}`},
		Flags: map[string]string{"to": "yaml"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "9007199254740993") {
		t.Fatalf("lost precision: %q", out.Stdout)
	}
}

func TestYAMLJSONPreservesUint64OverflowDigits(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("yaml-json")
	const digits = "18446744073709551617"
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`{"x":` + digits + `}`},
		Flags: map[string]string{"to": "yaml"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, digits) {
		t.Fatalf("lost precision: %q", out.Stdout)
	}
	if strings.Contains(out.Stdout, `"`+digits+`"`) || strings.Contains(out.Stdout, `'`+digits+`'`) {
		t.Fatalf("bigint quoted as string: %q", out.Stdout)
	}
	if strings.Contains(out.Stdout, "e+") || strings.Contains(out.Stdout, "E+") {
		t.Fatalf("scientific float: %q", out.Stdout)
	}
}

func TestCSVToJSONRejectsEmptyHeader(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)
	tool, _ := reg.Get("csv-to-json")
	_, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader("a,\nfirst,second\n"),
	})
	if err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("err=%v", err)
	}
}
