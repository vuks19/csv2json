# CSV to JSON converter

A small command-line tool, written in Go, that converts a CSV file into a JSON array of objects.

## Purpose

CSV stores every value as plain text. This tool turns each row into a JSON object, using the header row for the keys, and converts numbers and booleans to real JSON types. That makes the data ready for APIs, scripts or test fixtures.

Rows are read and written one at a time, so large files don't need to fit in memory. It uses only the Go standard library.

## Requirements

Go 1.26.5 or later (the version set in `go.mod`).

## Usage

Run it directly:

```sh
go run . -source data.csv -output output.json
```

Or build a binary first:

```sh
go build
./csv-to-json-parser -source data.csv -output output.json
```

| Flag      | Required | Default       | Description                              |
| --------- | -------- | ------------- | ---------------------------------------- |
| `-source` | yes      |               | CSV file to read; must end in `.csv`     |
| `-output` | no       | `output.json` | JSON file to write; must end in `.json`  |

An existing output file is replaced without warning, but only after the whole conversion succeeds; a failed run leaves it untouched. The tool prints nothing on success; on failure it logs the error and exits with status 1.

## Example

Input, `data.csv`:

```csv
id,name,email,city,yes
1,Ana Jovanovic,ana@example.com,Nis,false
2,Marko Petrovic,marko@example.com,Belgrade,true
```

Output, `output.json`:

```json
[

    {
        "city": "Nis",
        "email": "ana@example.com",
        "id": 1,
        "name": "Ana Jovanovic",
        "yes": false
    },
    {
        "city": "Belgrade",
        "email": "marko@example.com",
        "id": 2,
        "name": "Marko Petrovic",
        "yes": true
    }
]
```

Keys are sorted alphabetically, not kept in CSV column order.

## Conversion rules

Values are trimmed of surrounding whitespace, then converted by the first rule that matches:

| CSV value                          | JSON value                     |
| ---------------------------------- | ------------------------------ |
| Valid JSON number, e.g. `42`, `-1.50`, `1e3` | number, digits unchanged |
| `true` / `false`, any letter case  | boolean                        |
| Anything else                      | string                         |
| Empty                              | empty string `""`, not `null`  |

Input requirements:

- The first row must be a header with unique, non-blank names. Whitespace around header names is kept, so `a, b` produces the keys `"a"` and `" b"`.
- Every row must have the same number of fields as the header.
- The delimiter must be a comma. Quoted fields and a UTF-8 byte order mark are supported.

Text that only looks like a number stays a string: leading zeros (`00123`), a leading plus (`+38160123`), `NaN`, `Infinity`, hexadecimal (`0x10`), a missing digit around the decimal point (`.5`, `5.`), and numbers too large for a 64-bit float (`1e999`).

## Limitations

- There is no option to force a column to text, so an ID or phone number made only of digits with no leading zero becomes a number.
- Very large integers are written exactly, but some JSON readers, including JavaScript, round integers beyond 2^53.
