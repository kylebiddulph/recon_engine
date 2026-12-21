# Reconciliation engine

The goal is a deterministic CLI Kyle can explain and debug in the interview. Discuss one task at a time, review the draft with Kyle before applying it and wait for his final review before committing.

## Handoff

- **Last completed** — Updated the exported Go comments to explain matching priority, input rejection, report write order and embedded configuration.
- **Next** — Review CLI test coverage for stdout, failed writes and exact JSON quantities.
- **Output paths** — No collision check for this submission. The caller must choose an output file distinct from all three inputs.
- **Manual pins** — Assume each pin refers to existing IDs in the full inputs and no ID is pinned twice on its own side. Apply a pin only if both records meet the cutoff. Otherwise leave any eligible partner available for automatic matching.
- **Confirmed** — The CLI parses `--as-of` once, passes the parsed time to the engine and preserves the original text in the report.
- **Scope** — Keep the fixed decimal formatting and all six summary counts. No fuzzy matching or web UI for this submission.
- **ADR discussion** — Align ADR-0001 with embedded settings and named booleans. Record valid, non-conflicting pins and BOM-free UTF-8 input in ADR-0003 after wording review.

## Refactor checklist

Work in this order. Review each proposed change with Kyle before editing. Keep the CLI reports and exit behaviour unchanged. Run `go test -count=1 ./cmd/recon` after each refactor.

### 1. Establish regression coverage

- [x] Replace the engine's partial fixture comparisons with a CLI integration test. Build once, supply fixture directories through `fixtureDirectories` and compare complete parsed reports with `cmp.Diff`.
- [x] Remove the unused fuzzy matcher, match kind, example and test exception. Keep `matched_fuzzy: 0` in the report.
- [x] Retain the invalid-input test for ordered diagnostics, non-zero exit and no report.
- [ ] Add focused tests only for gaps the fixtures cannot expose, starting with equivalent `Z` and `+00:00` timestamps and out-of-order IDs.

### 2. Trim shared models

- [x] Keep source lines in ingestion diagnostics only. Remove `Record.Line` and `ManualPin.Line`.
- [x] Stop retaining `Record.Memo` while still requiring the `memo` CSV header.
- [x] Remove `Result.AsOf`. Keep the parsed cutoff for comparison and the original CLI text for reporting.
- [x] Group `ManualPin` with the matching types. Keep `OriginalTimestamp` for unmatched records.

### 3. Simplify reconciliation

- [x] Keep `matchingStrategy` beside `Reconcile` so the ordered strategy list makes precedence explicit. Retain shared automatic matching logic.
- [x] Use `model.Result` for both independent strategy results and the final reconciliation.
- [x] Share the first-available search across automatic matchers. Preserve one-time consumption and inclusive tolerances. Compare exact timestamps with `time.Time.Equal` so equivalent instants match across locations.

### 4. Simplify ingestion

- [x] Read directly from the open file with `csv.NewReader`. Assume UTF-8 CSV without a BOM.
- [x] Convert each CSV record as it is read instead of retaining `csvFile` and all intermediate rows.
- [x] Share error collection between transaction and manual readers. Preserve header validation, exact decimal parsing, multiline source positions and diagnostic order.

### 5. Simplify reporting

- [x] Give matching priority one owner. Avoid repeated `slices.Index` searches during sorting. Preserve tier order, then ours ID, and sort unmatched records by ID.
- [x] Review `model.Extended` and `report.extendedFields` together. Keep separate representations where JSON formatting or field omission differs from domain behaviour.
- [x] Make signed timestamp difference formatting easier to read. Keep fixed scales for money (2), seconds (3) and FX rates (6), and preserve original timestamp text.

### 6. Review configuration and CLI boundaries

- [x] Check whether matching rules can be separated from JSON loading more simply. Keep embedded configuration, validation at startup and explicit engine inputs.
- [x] Keep the execution flow in `main` rather than extracting `run`. Use `args` in both `main` and `parseArgs` without changing exit codes or diagnostics.

### 7. Review package layout and documentation

- [x] Keep shared business types in `internal/model` and private types in their owning packages. No file consolidation needed.
- [x] Document exported contracts and non-obvious decisions. Remove comments that repeat the code.
- [ ] Agree on ADR wording before editing: embedded configuration and `required_matches` in ADR-0001; candidate contention and valid, non-conflicting manual pins in ADR-0003.

## 1. Models

- [x] Define core and extended records, preserve the original timestamp and represent manual pins.
- [x] Parse money, FX rates and UTC timestamps.
- [x] Review model layout and responsibilities.
- [x] Document exported types and functions. Explain precision limits, accepted input, the UTC assumption and errors so callers can rely on the comments.
- [ ] Add table tests for negative and zero amounts, precision boundaries, exponent notation, `.5`, `1.`, fractional UTC timestamps and invalid input.
- [ ] Review the model against the five criteria and check ADR coverage.

## 2. Ingestion

- [x] Read transaction and manual CSVs, validate headers and separate row issues from file errors.
- [x] Replace quarantine with validation errors for every identifiable invalid row. Test mixed CSV and conversion failures in source order.
- [x] Reject empty IDs and rely on the assignment's per-file uniqueness guarantee (ADR-0003 A3).
- [x] Review complexity and document single-pass CSV reading, row rejection and fatal errors.
- [x] Apply ADR-0003 A2 in `readCSV`. Treat malformed final records like any other malformed record.
- [ ] Test reordered headers, quoted fields, header-only manual input, partial extended columns, malformed rows, final records with and without a newline, and issue ordering.
- [ ] Review ingestion and check ADR coverage.

## 3. Reconciliation

Keep `Reconcile` as the public entry point. Filter both sides, then apply manual, exact and rule-based matching in that order. Build the result once at the end.

- [x] Load and validate amount and time tolerances from embedded `internal/config/config.json` in main. Edit and rebuild to change them.
- [x] Add `required_matches` booleans. Default `currency` and `party_email` to true and `quantity`, `price_per_share` and `fx_rate` to false.
- [x] Require equality for enabled fields in exact and rule-based matching when both records are extended. Manual pins bypass these checks.
- [ ] Agree on threshold values and candidate tie-breaking. Revisit ADR-0003 on contention. Keep matching rules in Go.
- [x] Define MatchKind, Match and Result using the existing Record type.
- [x] Filter both sides by timestamp <= as-of before matching.
- [x] Apply manual pins first when both records are eligible. Otherwise leave any eligible record available for automatic matching.
- [x] Agree that manual pins are valid and non-conflicting before cutoff filtering. Keep CSV validation, but do not add a separate reference or conflict check.
- [x] Apply exact matching across remaining records, ignoring memo.
- [x] Run manual and exact strategies in priority order through the private matcher interface.
- [x] Apply rule-based matching after exact matching, ignoring memo.
- [x] Consume each record at most once, choose candidates deterministically and collect unmatched records on both sides.
- [x] Run examples 1–3 through ingestion and Reconcile and compare classifications with the expected reports.
- [x] Verify exact priority over a rule-based candidate in `example_6_exact_priority`.
- [x] Verify manual priority over an available exact match in example 5.
- [x] Verify cutoff and tolerance boundaries, currency and email mismatches, candidate contention and manual pins across the cutoff in examples 7–11 and 13. Repeat the fixture tests to check determinism.
- [ ] Review the engine and check pivotal decisions against the ADRs.

## 4. CLI and report

- [x] Accept the five required `recon run` flags and load all three CSVs.
- [x] Verify that errors across all three files are reported together and the CLI exits non-zero without writing a report.
- [x] Parse the cutoff and call the engine with the loaded matching configuration.
- [x] Write the report to `--output`. On write failure, report the error to stderr and exit non-zero.
- [x] Produce the required JSON with all six counts and empty arrays. Format signed ours-minus-theirs differences to two decimal places for money and three for seconds.
- [x] Sort matches by tier priority then ours ID and unmatched rows by ID.
- [x] Check unmatched output against examples 2 and 3. They omit memo, preserve timestamp text and use numeric quantity where present.
- [x] After writing the report, print the six labelled counts and output path to stdout. Exit 0.
- [x] Run the built CLI from fresh directories and compare the complete parsed JSON, including array order, against the supported examples.

## 5. Submission

- [ ] Write the README covering installation, usage, decisions, limitations, another day of work and AI assistance.
- [ ] Review ADRs and assumptions. Run `go test ./...`, `go vet ./...` and `gofmt -l cmd internal`.
- [ ] Practise a ten-minute walkthrough and trace a failing case.
- [ ] Verify the zip from a clean directory with the README at the archive root. Include the new decimal parser and report package.

## Optional after the CLI works

Consider fuzz tests only if time permits. The brief gives no FX conversion formula. Leave conversion out unless clarified.
