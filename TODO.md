# Reconciliation engine

The goal is a deterministic CLI Kyle can explain and debug in the interview. Discuss one task at a time, review the draft with Kyle before applying it and wait for his final review before committing.

## Handoff

- **Last completed** — Main loads tolerances and all five required match settings. Go tests, vet and formatting passed. Manually verified defaults, inverted settings and rejection of an unknown field.
- **Next** — Decide how to handle manual pins that reference missing records, records after the cutoff or records already pinned.
- **Confirmed** — Input timestamps are always UTC. Parse them for comparisons and preserve fractional seconds. No explicit UTC conversion is needed.
- **Open findings** — Valid files currently produce a count summary and exit 1. Replace that temporary branch when wiring the engine and report. The CLI requires `--as-of` and `--output` but does not yet parse the cutoff or write a report.
- **ADR discussion** — ADR-0001 still describes a configuration flag and an identity field list. The agreed design uses embedded settings and named booleans.

## 1. Models

- [x] Define core and extended records, preserve the original timestamp and represent manual pins.
- [x] Parse money, FX rates and UTC timestamps.
- [ ] Review model layout and responsibilities.
- [ ] Document exported types and functions. Explain precision limits, accepted input, the UTC guarantee and errors so callers can rely on the comments.
- [ ] Add table tests for negative and zero amounts, precision boundaries, exponent notation, `.5`, `1.`, fractional UTC timestamps and invalid input.
- [ ] Review the model against the five criteria and check ADR coverage.

## 2. Ingestion

- [x] Read transaction and manual CSVs, validate headers and separate row issues from file errors.
- [x] Replace quarantine with validation errors for every identifiable invalid row. Test mixed CSV and conversion failures in source order.
- [x] Reject empty IDs and rely on the assignment's per-file uniqueness guarantee (ADR-0003 A3).
- [x] Review complexity and document in-memory CSV reading, row rejection and fatal errors.
- [x] Apply ADR-0003 A2 in `readRows`. Remove special truncation checks and treat malformed final records like any other malformed record.
- [ ] Test reordered headers, quoted fields, header-only manual input, partial extended columns, malformed rows, final records with and without a newline, and issue ordering.
- [ ] Copy the four supplied examples into `testdata/examples/` and verify their inputs load without issues.
- [ ] Review ingestion and check ADR coverage.

## 3. Reconciliation

- [x] Load and validate amount and time tolerances from embedded `internal/config/config.json` in main. Edit and rebuild to change them.
- [x] Add `required_matches` booleans. Default `currency` and `party_email` to true and `quantity`, `price_per_share` and `fx_rate` to false.
- [ ] Require equality for enabled fields in exact and rule-based matching when both records are extended. Manual pins bypass these checks.
- [ ] Agree on threshold values, invalid pins and candidate tie-breaking. Revisit ADR-0003 on contention. Keep matching rules in Go.
- [ ] Define the result and filter both sides by timestamp <= as-of before matching.
- [ ] Apply valid manual pins first, even when automatic rules disagree.
- [ ] Apply exact matching across remaining records, then rule-based matching. Ignore memo in both tiers.
- [ ] Consume each record at most once, choose candidates deterministically and collect unmatched records on both sides.
- [ ] Test priority, conflicting candidates, cutoff and tolerance boundaries, extended fields and repeatability.
- [ ] Review the engine and check pivotal decisions against the ADRs.

## 4. CLI and report

- [x] Accept the five required `recon run` flags and load all three CSVs.
- [x] Verify that errors across all three files are reported together and the CLI exits non-zero without writing a report.
- [ ] Pass the loaded matching configuration to the engine.
- [ ] Parse the cutoff, call the engine and write the report to `--output`. Exit 0 on success.
- [ ] Produce the required JSON with all six counts and empty arrays. Format signed ours-minus-theirs differences to two decimal places for money and three for seconds.
- [ ] Sort matches by tier priority then ours ID and unmatched rows by ID.
- [ ] Check unmatched output against examples 2 and 3. They omit memo, preserve timestamp text and use numeric quantity where present.
- [ ] Provide a readable CLI view.
- [ ] Run the built CLI twice from fresh directories. Compare parsed JSON including array order against examples 1–3. For example 4, verify exact and rule-based pairs and expect the bonus pair to remain unmatched until fuzzy matching exists.

## 5. Submission

- [ ] Write the README covering installation, usage, decisions, limitations, another day of work and AI assistance.
- [ ] Review ADRs and assumptions. Run `go test ./...`, `go vet ./...` and `gofmt -l cmd internal`.
- [ ] Practise a ten-minute walkthrough and trace a failing case.
- [ ] Verify the zip from a clean directory with the README at the archive root.

## Optional after the CLI works

Consider a read-only web view, fuzzy matching or fuzz tests only if time permits. The brief gives no FX conversion formula. Leave conversion out unless clarified.
