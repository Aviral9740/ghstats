# ghstats

A zero-dependency Go CLI tool that fetches and displays key statistics for any public GitHub repository using only the Go standard library.

## Usage

Run directly with `go run`:

```bash
go run . -repo meshery/meshery
```

Example output:

```text
Repository:  meshery/meshery
Description: Meshery, the cloud native manager
Language:    Go
Stars:       12492
Forks:       4459
Open Issues: 3105
URL:         https://github.com/meshery/meshery
```

Output as indented JSON:

```bash
go run . -repo meshery/meshery -json
```

Customize the request timeout:

```bash
go run . -repo golang/go -timeout 10s
```

Or build a standalone binary:

```bash
go build -o ghstats .
./ghstats -repo meshery/meshery
```

## Flags

| Flag | Type | Default | Description |
| --- | --- | --- | --- |
| `-repo` | `string` | `meshery/meshery` | Target GitHub repository in `owner/name` format |
| `-timeout` | `duration` | `5s` | HTTP request timeout |
| `-json` | `bool` | `false` | Print repository stats as indented JSON |

## Testing & Verification

Unit tests use table-driven cases and `net/http/httptest` (no live network calls required):

```bash
gofmt -l .
go vet ./...
go test -v -race ./...
```