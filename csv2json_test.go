package csv2json_test

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/vuks19/csv2json"
)

func ExampleConvert() {
	in := strings.NewReader("id,name,active\n1,Emily,true\n")
	opts := csv2json.Options{NumericColumns: []string{"id"}}
	if err := csv2json.Convert(in, os.Stdout, opts); err != nil {
		panic(err)
	}
	// Output:
	// [
	//
	//     {
	//         "active": true,
	//         "id": 1,
	//         "name": "Emily"
	//     }
	// ]
}

func TestConvertValues(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		numeric bool
		want    any
	}{
		{"integer", "42", true, json.Number("42")},
		{"digits unchanged", "-1.50", true, json.Number("-1.50")},
		{"exponent", "1e3", true, json.Number("1e3")},
		{"large integer", "12345678901234567890", true, json.Number("12345678901234567890")},
		{"number in unlisted column", "42", false, "42"},
		{"leading zeros", "00123", true, "00123"},
		{"leading plus", "+1202", true, "+1202"},
		{"NaN", "NaN", true, "NaN"},
		{"hexadecimal", "0x10", true, "0x10"},
		{"no leading digit", ".5", true, ".5"},
		{"no trailing digit", "5.", true, "5."},
		{"out of range", "1e999", true, "1e999"},
		{"boolean", "TRUE", false, true},
		{"boolean in numeric column", "false", true, false},
		{"whitespace trimmed", "  hi  ", false, "hi"},
		{"empty", "", false, ""},
		{"empty in numeric column", "", true, ""},
		{"quoted comma", `"a,b"`, false, "a,b"},
		{"array stays a string", `"[1,2]"`, true, "[1,2]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var opts csv2json.Options
			if tt.numeric {
				opts.NumericColumns = []string{"v"}
			}
			got := convert(t, "k,v\nx,"+tt.value+"\n", opts)
			want := []map[string]any{{"k": "x", "v": tt.want}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %#v, want %#v", got, want)
			}
		})
	}
}

func TestConvertRows(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []map[string]any
	}{
		{"header only", "a,b\n", []map[string]any{}},
		{"several rows", "a\n1\n2\n", []map[string]any{{"a": "1"}, {"a": "2"}}},
		{"BOM and header whitespace", "\ufeffa, b\n1,2\n", []map[string]any{{"a": "1", "b": "2"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := convert(t, tt.input, csv2json.Options{}); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestConvertErrors(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		numeric []string
	}{
		{"empty input", "", nil},
		{"duplicate header", "a, a\n1,2\n", nil},
		{"blank header", "a, \n1,2\n", nil},
		{"unknown numeric column", "a\n1\n", []string{"A"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			err := csv2json.Convert(strings.NewReader(tt.input), &out, csv2json.Options{NumericColumns: tt.numeric})
			if err == nil {
				t.Fatal("expected an error")
			}
			if out.Len() != 0 {
				t.Errorf("wrote %q before failing", out.String())
			}
		})
	}
}

func TestConvertFieldCount(t *testing.T) {
	err := csv2json.Convert(strings.NewReader("a,b\n1\n"), &strings.Builder{}, csv2json.Options{})
	if !errors.Is(err, csv.ErrFieldCount) {
		t.Errorf("got %v, want csv.ErrFieldCount", err)
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestConvertWriteError(t *testing.T) {
	want := errors.New("disk full")
	err := csv2json.Convert(strings.NewReader("a\n1\n"), failingWriter{want}, csv2json.Options{})
	if !errors.Is(err, want) {
		t.Errorf("got %v, want %v", err, want)
	}
}

func convert(t *testing.T, input string, opts csv2json.Options) []map[string]any {
	t.Helper()
	var out strings.Builder
	if err := csv2json.Convert(strings.NewReader(input), &out, opts); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(strings.NewReader(out.String()))
	dec.UseNumber()
	var got []map[string]any
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out.String())
	}
	return got
}
