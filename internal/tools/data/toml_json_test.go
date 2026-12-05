package data_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestTOMLJSONToJSONDatesAndInts(t *testing.T) {
	tool := mustDataTool(t, "toml-json")
	in := "" +
		"d = 2020-01-02\n" +
		"t = 07:32:00\n" +
		"dt = 2020-01-02T07:32:00.5\n" +
		"od = 2020-01-02T07:32:00-05:00\n" +
		"n = 9007199254740993\n" +
		"f = 1.5\n" +
		"people = [{ name = \"ada\" }]\n"
	out, err := tool.Run(context.Background(), registry.Input{Stdin: strings.NewReader(in)})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"d": "2020-01-02"`,
		`"t": "07:32:00"`,
		`"dt": "2020-01-02T07:32:00.5"`,
		`"od": "2020-01-02T07:32:00-05:00"`,
		"9007199254740993",
		"1.5",
		`"name": "ada"`,
	} {
		if !strings.Contains(out.Stdout, want) {
			t.Errorf("missing %s in %s", want, out.Stdout)
		}
	}
	if strings.Contains(out.Stdout, "9007199254740993.0") || strings.Contains(out.Stdout, "e+") {
		t.Fatalf("integer coerced: %s", out.Stdout)
	}
	if strings.Contains(out.Stdout, "T00:00:00") || strings.Contains(out.Stdout, "0000-01-01") {
		t.Fatalf("date leaked a time zone: %s", out.Stdout)
	}
}

func TestTOMLJSONToTOML(t *testing.T) {
	tool := mustDataTool(t, "toml-json")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`{"n":9007199254740993,"f":1.5,"s":"hi"}`},
		Flags: map[string]string{"to": "toml"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"n = 9007199254740993",
		"f = 1.5",
		`s = "hi"`,
	} {
		if !strings.Contains(out.Stdout, want) {
			t.Errorf("missing %s in %s", want, out.Stdout)
		}
	}
	if strings.Contains(out.Stdout, `"`+"9007199254740993"+`"`) || strings.Contains(out.Stdout, "e+") {
		t.Fatalf("integer coerced: %s", out.Stdout)
	}
}

func TestTOMLJSONRejectsNull(t *testing.T) {
	tool := mustDataTool(t, "toml-json")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`{"keep":1,"drop":null}`},
		Flags: map[string]string{"to": "toml"},
	})
	if err == nil || !strings.Contains(err.Error(), "null") || !strings.Contains(err.Error(), "/drop") {
		t.Fatalf("err=%v", err)
	}
	if out.Stdout != "" {
		t.Fatalf("partial toml %q", out.Stdout)
	}
}

func TestTOMLJSONRejectsNullInArray(t *testing.T) {
	tool := mustDataTool(t, "toml-json")
	_, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`{"items":[1,null]}`},
		Flags: map[string]string{"to": "toml"},
	})
	if err == nil || !strings.Contains(err.Error(), "/items/1") {
		t.Fatalf("err=%v", err)
	}
}

func TestTOMLJSONRejectsOversizedInteger(t *testing.T) {
	tool := mustDataTool(t, "toml-json")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`{"n":9223372036854775808}`},
		Flags: map[string]string{"to": "toml"},
	})
	if err == nil || !strings.Contains(err.Error(), "int64") {
		t.Fatalf("err=%v", err)
	}
	if out.Stdout != "" {
		t.Fatalf("partial toml %q", out.Stdout)
	}
}

func TestTOMLJSONRejectsInexactFloat(t *testing.T) {
	tool := mustDataTool(t, "toml-json")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`{"n":1e309}`},
		Flags: map[string]string{"to": "toml"},
	})
	if err == nil || !strings.Contains(err.Error(), "float64") {
		t.Fatalf("err=%v", err)
	}
	if out.Stdout != "" {
		t.Fatalf("partial toml %q", out.Stdout)
	}
}

func TestTOMLJSONRejectsNonTable(t *testing.T) {
	tool := mustDataTool(t, "toml-json")
	_, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{`[1,2]`},
		Flags: map[string]string{"to": "toml"},
	})
	if err == nil || !strings.Contains(err.Error(), "table") {
		t.Fatalf("err=%v", err)
	}
}
