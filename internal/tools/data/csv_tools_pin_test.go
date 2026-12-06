package data_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/data"
)

func TestCSVToolsCharacterization(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	data.Register(reg)

	cases := []struct {
		name  string
		tool  string
		input string
		flags map[string]string
		want  string
		ctype string
	}{
		{
			name:  "csv-to-tsv",
			tool:  "csv-to-tsv",
			input: "a,b\n1,2\n",
			want:  "a\tb\n1\t2\n",
			ctype: "text/tab-separated-values",
		},
		{
			name:  "tsv-to-csv",
			tool:  "tsv-to-csv",
			input: "a\tb\n1\t2\n",
			want:  "a,b\n1,2\n",
			ctype: "text/csv",
		},
		{
			name:  "csv-delimiter-converter",
			tool:  "csv-delimiter-converter",
			input: "a|b\n1|2\n",
			flags: map[string]string{"from": "|", "to": ","},
			want:  "a,b\n1,2\n",
			ctype: "text/plain",
		},
		{
			name:  "csv-formatter",
			tool:  "csv-formatter",
			input: "a,b\n1,2\n",
			want:  "a,b\n1,2\n",
			ctype: "text/csv",
		},
		{
			name:  "csv-validator",
			tool:  "csv-validator",
			input: "a,b\n1,2\n",
			want:  "valid\nrows=2\n",
			ctype: "text/plain",
		},
		{
			name:  "csv-cleaner",
			tool:  "csv-cleaner",
			input: "a,b\n , \n1, 2 \n",
			want:  "a,b\n1,2\n",
			ctype: "text/csv",
		},
		{
			name:  "csv-duplicates",
			tool:  "csv-duplicates",
			input: "a,b\n1,2\n1,2\n3,4\n",
			want:  "a,b\n1,2\n3,4\n",
			ctype: "text/csv",
		},
		{
			name:  "csv-missing",
			tool:  "csv-missing",
			input: "a,b\n1,\n,2\n",
			want:  "row=2 col=2\nrow=3 col=1\n",
			ctype: "text/plain",
		},
		{
			name:  "csv-analyzer",
			tool:  "csv-analyzer",
			input: "a,b\n1,2\n3,4\n",
			want:  "rows=3\ncols=2\n",
			ctype: "text/plain",
		},
		{
			name:  "csv-chart",
			tool:  "csv-chart",
			input: "label,n\nalpha,3\nbeta,1\n",
			flags: map[string]string{"header": "true"},
			want:  "alpha | ###\nbeta | #\n",
			ctype: "text/plain",
		},
		{
			name:  "csv-merge-columns",
			tool:  "csv-merge-columns",
			input: "a,b,c\n1,2,3\n",
			flags: map[string]string{"a": "1", "b": "2", "sep": "-"},
			want:  "a,b,c,a-b\n1,2,3,1-2\n",
			ctype: "text/csv",
		},
		{
			name:  "csv-split-column",
			tool:  "csv-split-column",
			input: "a b,c\nx y,z\n",
			flags: map[string]string{"column": "1", "sep": " "},
			want:  "a,c,b\nx,z,y\n",
			ctype: "text/csv",
		},
		{
			name:  "csv-sort-filter-all",
			tool:  "csv-sort-filter",
			input: "h,v\nb,2\na,1\nc,3\n",
			flags: map[string]string{"column": "1", "header": "true"},
			want:  "h,v\na,1\nb,2\nc,3\n",
			ctype: "text/csv",
		},
		{
			name:  "csv-sort-filter-contains",
			tool:  "csv-sort-filter",
			input: "h,v\nab,1\nax,2\nbb,3\n",
			flags: map[string]string{"column": "1", "header": "true", "contains": "a"},
			want:  "h,v\nab,1\nax,2\n",
			ctype: "text/csv",
		},
		{
			name:  "csv-to-sql",
			tool:  "csv-to-sql",
			input: "id,name\n1,O'Neil\n",
			flags: map[string]string{"table": "t"},
			want:  "INSERT INTO t (id, name) VALUES ('1', 'O''Neil');\n",
			ctype: "text/plain",
		},
		{
			name:  "mock-csv",
			tool:  "mock-csv",
			flags: map[string]string{"rows": "2"},
			want:  "id,name,value\n1,item-1,10\n2,item-2,20\n",
			ctype: "text/csv",
		},
		{
			name:  "mock-data-generator",
			tool:  "mock-data-generator",
			flags: map[string]string{"count": "2"},
			want:  "[\n  {\n    \"id\": 1,\n    \"name\": \"item-1\"\n  },\n  {\n    \"id\": 2,\n    \"name\": \"item-2\"\n  }\n]\n",
			ctype: "application/json",
		},
		{
			name:  "statistics-calculator",
			tool:  "statistics-calculator",
			input: "1 2 3 4",
			want:  "count=4\nsum=10\nmean=2.5\nvariance=1.25\nstddev=1.118033988749895\n",
			ctype: "text/plain",
		},
		{
			name:  "standard-deviation",
			tool:  "standard-deviation",
			input: "1 2 3 4",
			want:  "stddev=1.118033988749895\n",
			ctype: "text/plain",
		},
		{
			name:  "percentile-calculator",
			tool:  "percentile-calculator",
			input: "1 2 3 4",
			flags: map[string]string{"p": "50"},
			want:  "2.5\n",
			ctype: "text/plain",
		},
		{
			name:  "json-escape",
			tool:  "json-escape",
			input: "hello \"world\"",
			want:  "\"hello \\\"world\\\"\"",
			ctype: "application/json",
		},
		{
			name:  "json-unescape",
			tool:  "json-unescape",
			input: "\"hello \\\"world\\\"\"",
			want:  "hello \"world\"",
			ctype: "text/plain",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tool, ok := reg.Get(tc.tool)
			if !ok {
				t.Fatalf("tool %q missing", tc.tool)
			}
			in := registry.Input{Flags: tc.flags}
			if tc.input != "" {
				in.Stdin = strings.NewReader(tc.input)
			}
			out, err := tool.Run(context.Background(), in)
			if err != nil {
				t.Fatal(err)
			}
			if out.Stdout != tc.want || out.ContentType != tc.ctype {
				t.Fatalf("stdout=%q ctype=%q\nwant stdout=%q ctype=%q", out.Stdout, out.ContentType, tc.want, tc.ctype)
			}
		})
	}
}
