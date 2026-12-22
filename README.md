# Reconciliation engine

## Build and run

Install [Go](https://go.dev/dl/) 1.27.5 or later. From the repository root:

```sh
go build -o recon ./cmd/recon
example=testdata/examples/example_1_basic
./recon run \
  --ours "$example/ours.csv" \
  --theirs "$example/theirs.csv" \
  --manual "$example/manual.csv" \
  --as-of "$(cat "$example/as_of.txt")" \
  --output report.json
```

## Design

I kept CSV parsing and JSON reporting separate so I could test matching in memory. Exact decimals avoid rounding errors in financial comparisons. Embedding the matching rules lets the CLI run from any directory without a config file.

I prioritised the CLI and deterministic matching over a web UI and optional fuzzy matching within the time budget.

## With another day

I’d test failed writes and ambiguous matches with reordered inputs, then benchmark larger files before deciding whether to index candidates.

## AI assistance

I used AI to discuss design, review and refactor Go code, write parts of the reporting code and tests, generate examples and draft documentation.
