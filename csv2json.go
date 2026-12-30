// Package csv2json converts CSV data into a JSON array of objects.
//
// The header row supplies the object keys. Values are trimmed of surrounding
// whitespace; true and false (in any letter case) become booleans, valid JSON
// numbers in the chosen columns become numbers, and everything else stays a
// string.
package csv2json

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// Options configures Convert. The zero value is ready to use.
type Options struct {
	// NumericColumns lists the header names whose values are written as JSON
	// numbers when they are valid ones. Names must match the header exactly.
	NumericColumns []string
}

// Convert reads CSV from r and writes a JSON array of objects to w, one row at
// a time. The first row must be a header with unique, non-blank names, and
// every row must have the same number of fields as the header.
//
// If Convert returns an error, w may already hold partial, invalid JSON.
func Convert(r io.Reader, w io.Writer, opts Options) error {
	reader := csv.NewReader(r)

	keys, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return errors.New("missing header row")
	}
	if err != nil {
		return fmt.Errorf("reading header: %w", err)
	}

	for i := range keys {
		keys[i] = strings.TrimSpace(strings.TrimPrefix(keys[i], "\ufeff"))
	}

	if !validKeys(keys) {
		return errors.New("invalid or duplicate keys in header")
	}

	for _, col := range opts.NumericColumns {
		if !slices.Contains(keys, col) {
			return fmt.Errorf("numeric column %q is not in the header", col)
		}
	}

	if _, err := io.WriteString(w, "[\n"); err != nil {
		return err
	}

	first := true

	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("reading row: %w", err)
		}

		obj := make(map[string]any, len(keys))

		// The CSV reader guarantees that row has as many fields as the header.
		for i, key := range keys {
			obj[key] = parseValue(strings.TrimSpace(row[i]), key, opts.NumericColumns)
		}

		if !first {
			if _, err := io.WriteString(w, ","); err != nil {
				return err
			}
		}

		first = false

		data, err := json.MarshalIndent(obj, "    ", "    ")
		if err != nil {
			return err
		}
		if _, err := io.WriteString(w, "\n    "+string(data)); err != nil {
			return err
		}
	}

	_, err = io.WriteString(w, "\n]\n")
	return err
}

func parseValue(s, key string, numericColumns []string) any {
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
		if _, exists := set[key]; exists || key == "" {
			return false
		}
		set[key] = struct{}{}
	}
	return true
}
