package csvjson_test

import (
	"os"
	"path/filepath"
	"testing"

	csvjson "github.com/vuks19/csv-to-json-parser"
)

func TestConvertFile(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "in.csv")
	output := filepath.Join(dir, "out.json")

	write := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want string) {
		t.Helper()
		got, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("output is %q, want %q", got, want)
		}
		if _, err := os.Stat(output + ".tmp"); !os.IsNotExist(err) {
			t.Errorf("temporary file left behind: %v", err)
		}
	}

	write(output, "previous")
	write(source, "a,b\n1,2\n3\n")
	if err := csvjson.ConvertFile(source, output, csvjson.Options{}); err == nil {
		t.Fatal("expected an error")
	}
	check("previous")

	write(source, "a\n1\n")
	if err := csvjson.ConvertFile(source, output, csvjson.Options{}); err != nil {
		t.Fatal(err)
	}
	check("[\n\n    {\n        \"a\": \"1\"\n    }\n]\n")
}

func TestConvertFileMissingSource(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "out.json")
	err := csvjson.ConvertFile(filepath.Join(dir, "missing.csv"), output, csvjson.Options{})
	if !os.IsNotExist(err) {
		t.Errorf("got %v, want a not-exist error", err)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Errorf("output was created: %v", err)
	}
}
