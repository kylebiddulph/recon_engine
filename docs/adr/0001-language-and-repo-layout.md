# ADR-0001: Language and repo layout

**Status:** Accepted · 2026-12-16 · Amended 2026-12-16: libraries allowed where they replace real code

## Context
The suite tests us only through a `recon run` CLI, run in a fresh directory for each scenario. In the walkthrough we must debug a failing hidden scenario live, so matching logic has to be easy to isolate and reproduce. A web UI is recommended but optional.

## Decision
- **Go, standard library first.** It builds one static binary, and `encoding/csv`, `flag`, `net/http`, `embed` and `testing` cover most of what we need. We add a small, widely used library when it replaces code we would otherwise write and defend, such as `shopspring/decimal` for exact money.
- **Three layers, one package each, with dependencies flowing one way:**
  - `internal/model`: shared types only (records, money, pins). No logic, no I/O.
  - `internal/config`: loads and validates the matching config (see below).
  - `internal/ingest`: Layer 1. CSV goes in, model types come out.
  - `internal/engine`: Layer 2. Matching as a pure function: model types in, result out.
  - `internal/report`, `internal/web`: Layer 3. Turns the result into `report.json`, a CLI view and a UI.
  - `cmd/recon`: flag parsing and wiring, nothing else.
- Imports go `ingest → model ← engine ← report`. Only `cmd/` and `web/` see every layer.
- `testdata/examples/` holds the provided examples as golden tests, and `docs/adr/` holds these records.
- **Default matching config lives in `internal/config/defaults.json`**, next to the code that embeds and validates it (`go:embed` cannot reach files above its package). The README points to it. It holds only what the engine needs:
  - `amount_tolerance`: a decimal string, so it never becomes a float.
  - `time_tolerance`: a Go duration such as `"1s"`.
  - `identity_fields`: the extended columns that must be identical for any match. They are compared exactly, and the check is skipped when either side lacks extended fields.
- **The file is embedded in the binary as the defaults**, and `--config PATH` overrides it. There is no implicit lookup.
- **Config validation fails fast** on unknown keys, negative tolerances, or field names outside the extended set.
- **The engine receives the config as an ordinary argument**, never as global state.

## Consequences
- The engine never touches files or JSON. Any scenario can be reproduced as a plain unit test.
- A new input source, such as an HTTP upload or a database, changes only `ingest`.
- `internal/` marks the code as an application, not a library.
- Graders running in an empty directory get the same behaviour as the repo file, because the defaults are built in. Tests can construct a config inline to probe tolerance boundaries.
- Default values are placeholders until the engine design. They must reproduce the examples: 0.01 matches, 0.03 does not, and at least 0.5s is tolerated.
- Fuzzy settings and case-insensitive comparison are deliberately left out and are added only if we build them.
- Each dependency must earn its place. It is pinned in `go.sum` and named in the README, and `go build` still produces one static binary.
