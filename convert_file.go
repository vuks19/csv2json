package csv2json

import "os"

// ConvertFile converts the CSV file named source and writes the JSON to the
// file named output, replacing it if it exists.
//
// It writes to output+".tmp" first and renames it on success, so a failed
// conversion leaves an existing output file untouched.
func ConvertFile(source, output string, opts Options) error {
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

	err = Convert(file, outFile, opts)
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
