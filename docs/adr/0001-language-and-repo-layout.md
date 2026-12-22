# ADR-0001: Language and repository layout

**Status:** Accepted

## Context

The CLI must run from any working directory. Matching should be reproducible without reading files, parsing flags or building a JSON report.

## Decision

Use Go to build a single executable. The standard library handles CSV, flags, timestamps and JSON. `shopspring/decimal` keeps money and FX calculations exact. Tests use `go-cmp` to show differences between expected and actual reports.

`cmd/recon` parses arguments and coordinates the run. `internal/ingest` reads CSV into `internal/model` types. `internal/engine` reconciles those records in memory. `internal/report` converts the result into JSON and prints the summary only after the file write succeeds. Keeping report types separate prevents formatting and field omission rules from affecting comparisons.

`internal/config` embeds [the matching rules](../../internal/config/config.json) at build time. It validates the amount and time tolerances and rejects unknown keys at startup. Named `required_matches` booleans select the extended fields that must agree for automatic matches. The CLI passes the settings to the engine explicitly.

## Consequences

The binary needs no configuration file at runtime. A change to the embedded rules requires a rebuild. Callers can exercise the engine with different settings without changing the working directory or modifying global state.
