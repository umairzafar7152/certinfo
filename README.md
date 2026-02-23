# certinfo

A small CLI utility written in Go that retrieves and displays
X.509 certificate information from the IDeTRUST credential repository.

## Features

- Fetch certificate by DAID and CID
- Extract relevant X.509 metadata
- Output in text or JSON format
- Configurable HTTP timeout

## Build

```bash
go mod tidy
go build -o certinfo ./cmd/certinfo