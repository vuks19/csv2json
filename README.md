# CSV to JSON converter

A small Go package and command-line tool that converts a CSV file into a JSON array of objects.

## Purpose

CSV stores every value as plain text. This tool turns each row into a JSON object, using the header row for the keys, and converts booleans, plus numbers in the columns you choose, to real JSON types. That makes the data ready for APIs, scripts or test fixtures.

Rows are read and written one at a time, so large files don't need to fit in memory. It uses only the Go standard library.

## Requirements

Go 1.21 or later (the version set in `go.mod`).

## Use as a package

```sh
go get github.com/vuks19/csv2json
```

```go
package main

import (
	"log"

	"github.com/vuks19/csv2json"
)

func main() {
	opts := csv2json.Options{NumericColumns: []string{"id"}}

	if err := csv2json.ConvertFile("data.csv", "output.json", opts); err != nil {
		log.Fatal(err)
	}
}
```

`ConvertFile` replaces an existing output file only if the conversion succeeds.

For data that isn't in a file, such as an HTTP upload, use `csv2json.Convert(r, w, opts)`, which accepts any `io.Reader` and `io.Writer`. If it returns an error, the writer may already hold partial JSON.

### Example: HTTP upload

This server converts an uploaded CSV and responds with JSON. It writes to memory first, so a failed conversion never sends partial JSON:

```go
package main

import (
	"bytes"
	"log"
	"net/http"

	"github.com/vuks19/csv2json"
)

func convert(w http.ResponseWriter, r *http.Request) {
	body := http.MaxBytesReader(w, r.Body, 10<<20) // allow up to 10 MB
	opts := csv2json.Options{NumericColumns: []string{"id"}}

	// Write to memory first, so a failure never sends partial JSON.
	var buf bytes.Buffer
	if err := csv2json.Convert(body, &buf, opts); err != nil {
		http.Error(w, "could not convert CSV: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	buf.WriteTo(w)
}

func main() {
	http.HandleFunc("/convert", convert)
	log.Fatal(http.ListenAndServe("localhost:8099", nil))
}
```

Start it with `go run .` in your own project, then send a file from another terminal:

```sh
curl --data-binary @data.csv http://localhost:8099/convert
```

Every column in `NumericColumns` must be in the uploaded CSV. An invalid CSV gets a `400` response with the error message.

## Use as a command-line tool

Install it:

```sh
go install github.com/vuks19/csv2json/cmd/csv2json@latest
csv2json -source data.csv -output output.json -numericCols "zip"
```

If you get `command not found`, see [Fixing `command not found`](#fixing-command-not-found).

Or run it from a clone of this repository:

```sh
go run ./cmd/csv2json -source data.csv -output output.json -numericCols "zip"
```

| Flag           | Required | Default       | Description                                             |
| -------------- | -------- | ------------- | ------------------------------------------------------- |
| `-source`      | yes      |               | CSV file to read; must end in `.csv`                    |
| `-output`      | no       | `output.json` | JSON file to write; must end in `.json`                 |
| `-numericCols` | no       |               | Comma-separated columns whose numbers become JSON numbers |

Names in `-numericCols` must match the header exactly, including case. Always put the list in quotes: `-numericCols "id, zip"`. Spaces around the commas are ignored, but without quotes the shell splits the list at the space and every name after it is silently dropped. A name that isn't in the header is an error. Without this flag, every number is written as a string.

An existing output file is replaced without warning, but only after the whole conversion succeeds; a failed run leaves it untouched. The tool prints nothing on success; on failure it logs the error and exits with status 1.

### Fixing `command not found`

If the install succeeded but your terminal can't find `csv2json`, Go's install folder isn't on your `PATH`. You only need to fix this once.

#### macOS (zsh)

1. Add Go's install folder to your `~/.zshrc`:

   ```sh
   echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.zshrc
   ```

2. Reload your shell settings:

   ```sh
   source ~/.zshrc
   ```

3. Run the `csv2json` command again. It should now work.

#### Linux (bash)

1. Add Go's install folder to your `~/.bashrc`:

   ```sh
   echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.bashrc
   ```

2. Reload your shell settings:

   ```sh
   source ~/.bashrc
   ```

3. Run the `csv2json` command again. It should now work.

#### Windows (PowerShell)

On Windows the error says that `csv2json` "is not recognized". The Go installer normally sets up `PATH` for you, so first open a new terminal and try again. If that doesn't help:

1. Add Go's install folder to your user `PATH`:

   ```powershell
   [Environment]::SetEnvironmentVariable("Path", [Environment]::GetEnvironmentVariable("Path", "User") + ";$(go env GOPATH)\bin", "User")
   ```

2. Close the terminal and open a new one. If you use a terminal inside an editor, restart the editor.

3. Run the `csv2json` command again. It should now work.

#### Still not working?

- **`go` is not found either**: Go isn't installed or isn't on your `PATH`. Install it from https://go.dev/dl/, then open a new terminal.
- **`csv2json` is still not found**: run `ls "$(go env GOPATH)/bin"` (it works in PowerShell too). If `csv2json` isn't listed, run the `go install` command again and check it for errors.

## Example

The first two rows of `data.csv`:

```csv
id,name,email,city,yes,number,zip
1,Emily Johnson,emily@example.com,New York,false,212-555-0101,10001
2,Michael Williams,michael@example.com,Chicago,true,312-555-0102,60601
```

Output with `-numericCols "zip"`:

```json
[

    {
        "city": "New York",
        "email": "emily@example.com",
        "id": "1",
        "name": "Emily Johnson",
        "number": "212-555-0101",
        "yes": false,
        "zip": 10001
    },
    {
        "city": "Chicago",
        "email": "michael@example.com",
        "id": "2",
        "name": "Michael Williams",
        "number": "312-555-0102",
        "yes": true,
        "zip": 60601
    }
]
```

`zip` becomes a number because it is listed; `id` is not listed, so it stays a string.

Keys are sorted alphabetically, not kept in CSV column order.

## Conversion rules

These apply to both the package and the command-line tool; `-numericCols` corresponds to `Options.NumericColumns`.

Values are trimmed of surrounding whitespace, then converted by the first rule that matches:

| CSV value                                                               | JSON value                    |
| ----------------------------------------------------------------------- | ----------------------------- |
| Valid JSON number in a `-numericCols` column, e.g. `42`, `-1.50`, `1e3` | number, digits unchanged      |
| `true` / `false`, any letter case, in any column                        | boolean                       |
| Anything else                                                           | string                        |
| Empty                                                                   | empty string `""`, not `null` |

Input requirements:

- The first row must be a header with unique, non-blank names. Whitespace around header names is trimmed, so `a, b` produces the keys `"a"` and `"b"`, and `a, a` is rejected as a duplicate.
- Every row must have the same number of fields as the header.
- The delimiter must be a comma. Quoted fields and a UTF-8 byte order mark are supported.

Even in a `-numericCols` column, text that isn't a valid JSON number stays a string, without an error: leading zeros (`00123`), a leading plus (`+12025550123`), `NaN`, `Infinity`, hexadecimal (`0x10`), a missing digit around the decimal point (`.5`, `5.`), and numbers too large for a 64-bit float (`1e999`).

## Limitations

- **Arrays and objects are not supported.** A value like `[1,2,3]` never becomes a JSON array, even in a `-numericCols` column:
  - Quoted in the CSV (`"[1,2,3]"`), it is written as the string `"[1,2,3]"`.
  - Unquoted, its commas split it into separate fields, so the row no longer matches the header and the whole conversion fails with `wrong number of fields`.
- A column whose name contains a comma can't be listed in `-numericCols`, though it works in `Options.NumericColumns`.
- Booleans are always converted; there is no option to keep `true` or `false` as text.
- Very large integers in numeric columns are written exactly, but some JSON readers, including JavaScript, round integers beyond 2^53.

## Contributing

Contributions are welcome, including bug reports, ideas, documentation fixes and code.

- **Open an issue first.** [Describe the bug or change](https://github.com/vuks19/csv2json/issues) so we can discuss it before you spend time on code. For small fixes, such as typos, go straight to a pull request.
- **Reporting a bug?** Include a small CSV sample, the options or flags you used, and the output you expected and got. Remove any private data from the sample.
- **Sending a pull request?** Keep it to one change, link the issue, add or update tests, and update this README if behavior changes. Please stick to the Go standard library.

Before you submit, format the code and run the checks:

```sh
gofmt -w .
go vet ./...
go test ./...
```

By contributing, you agree that your work is released under the project's [MIT license](LICENSE).
