// Command csv2json converts a CSV file into a JSON array of objects.
package main

import (
	"flag"
	"log"
	"path/filepath"
	"strings"

	"github.com/vuks19/csv2json"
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

	opts := csv2json.Options{NumericColumns: splitColumns(*numericCols)}

	if err := csv2json.ConvertFile(*sourceFile, *outputFile, opts); err != nil {
		log.Fatal(err)
	}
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
