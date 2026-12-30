// Command csv-to-json converts a CSV file into a JSON array of objects.
package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"
	"strings"

	csvjson "github.com/vuks19/csv-to-json-parser"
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

	if !strings.EqualFold(filepath.Ext(*outputFile), ".json") {
		log.Fatal("Output file must have a .json extension")
	}

	opts := csvjson.Options{NumericColumns: splitColumns(*numericCols)}

	if err := convertFile(*sourceFile, *outputFile, opts); err != nil {
		log.Fatal(err)
	}
}

// convertFile writes to a temporary file first, so a failed run keeps the
// existing output.
func convertFile(source, output string, opts csvjson.Options) error {
	file, err := os.Open(source)
	if err != nil {
		return err
	}
	defer file.Close()

	tmpFile := output + ".tmp"

	outFile, err := os.Create(tmpFile)
	if err != nil {
		return err
	}

	err = csvjson.Convert(file, outFile, opts)
	if closeErr := outFile.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmpFile, output)
	}
	if err != nil {
		os.Remove(tmpFile)
	}
	return err
}

func splitColumns(list string) []string {
	var columns []string
	for _, col := range strings.Split(list, ",") {
		if col = strings.TrimSpace(col); col != "" {
			columns = append(columns, col)
		}
	}
	return columns
}
