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
	"strconv"
	"strings"
)

func main() {
	sourceFile := flag.String("source", "", "Source file")
	outputFile := flag.String("output", "output.json", "Output file")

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

	outFile, err := os.Create(*outputFile)

	if err != nil {
		log.Fatal(err)
	}

	defer outFile.Close()

	reader := csv.NewReader(file)

	keys, err := reader.Read()

	if err != nil {
		log.Fatal(err)
	}

	for i := range keys {
		keys[i] = strings.TrimPrefix(keys[i], "\ufeff")
	}

	if ok := validKeys(keys); !ok {
		log.Fatal("Invalid or duplicate keys")
	}

	if _, err := outFile.WriteString("[\n"); err != nil {
		log.Fatal(err)
	}

	first := true

	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			log.Fatal(err)
		}

		obj := make(map[string]any, len(keys))

		for i, header := range keys {
			if i < len(row) {
				obj[header] = parseValues(strings.TrimSpace(row[i]))
			}
		}

		if !first {
			if _, err := outFile.WriteString(","); err != nil {
				log.Fatal(err)
			}
		}

		first = false

		bytes, err := json.MarshalIndent(obj, "    ", "    ")
		if err != nil {
			log.Fatal(err)
		}
		if _, err := outFile.WriteString("\n    " + string(bytes)); err != nil {
			log.Fatal(err)
		}
	}
	if _, err := outFile.WriteString("\n]\n"); err != nil {
		log.Fatal(err)
	}

}

func parseValues(s string) any {
	if i, err := strconv.Atoi(s); err == nil {
		return i
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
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
