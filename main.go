package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func main() {
	sourceFile := flag.String("source", "", "-source=data.csv")
	outputFile := flag.String("output", "output.json", "-output=data.json")
	numericCols := flag.String("numericCols", "", `-numericCols="zip, value"`)

	flag.Parse()

	if *sourceFile == "" {
		log.Fatal("Source file is required")
	}

	if !strings.EqualFold(filepath.Ext(*sourceFile), ".csv") {
		log.Fatal("Source file must have a .csv extension")
	}

	file, err := os.Open(*sourceFile)

	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	if !strings.EqualFold(filepath.Ext(*outputFile), ".json") {
		log.Fatal("Output file must have a .json extension")
	}

	// Write to a temporary file so a failed run keeps the existing output.
	tmpFile := *outputFile + ".tmp"

	outFile, err := os.Create(tmpFile)

	if err != nil {
		log.Fatal(err)
	}

	fail := func(v any) {
		outFile.Close()
		os.Remove(tmpFile)
		log.Fatal(v)
	}

	numericColumns := []string{}

	if *numericCols != "" {
		for _, col := range strings.Split(*numericCols, ",") {
			if col = strings.TrimSpace(col); col != "" {
				numericColumns = append(numericColumns, col)
			}
		}
	}

	reader := csv.NewReader(file)

	keys, err := reader.Read()

	if err != nil {
		fail(err)
	}

	for i := range keys {
		keys[i] = strings.TrimSpace(strings.TrimPrefix(keys[i], "\ufeff"))
	}

	if ok := validKeys(keys); !ok {
		fail("Invalid or duplicate keys")
	}

	for _, col := range numericColumns {
		if ok := slices.Contains(keys, col); !ok {
			fail("Invalid numeric column")
		}
	}

	if _, err := outFile.WriteString("[\n"); err != nil {
		fail(err)
	}

	first := true

	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			fail(err)
		}

		obj := make(map[string]any, len(keys))

		for i, key := range keys {
			if i < len(row) {
				obj[key] = parseValues(strings.TrimSpace(row[i]), key, numericColumns)
			}
		}

		if !first {
			if _, err := outFile.WriteString(","); err != nil {
				fail(err)
			}
		}

		first = false

		bytes, err := json.MarshalIndent(obj, "    ", "    ")
		if err != nil {
			fail(err)
		}
		if _, err := outFile.WriteString("\n    " + string(bytes)); err != nil {
			fail(err)
		}
	}
	if _, err := outFile.WriteString("\n]\n"); err != nil {
		fail(err)
	}

	if err := outFile.Close(); err != nil {
		fail(err)
	}
	if err := os.Rename(tmpFile, *outputFile); err != nil {
		fail(err)
	}
}

func parseValues(s, key string, numericColumns []string) any {
	if slices.Contains(numericColumns, key) {
		if _, err := strconv.ParseFloat(s, 64); err == nil && json.Valid([]byte(s)) {
			return json.Number(s)
		}
	}
	lower := strings.ToLower(s)
	if lower == "true" || lower == "false" {
		return lower == "true"
	}
	return s
}

func validKeys(keys []string) bool {
	set := make(map[string]struct{})

	for _, key := range keys {
		if _, exists := set[key]; exists {
			return false
		}
		if strings.TrimSpace(key) == "" {
			return false
		}

		set[key] = struct{}{}
	}
	return true
}
