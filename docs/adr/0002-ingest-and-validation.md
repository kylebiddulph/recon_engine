# ADR-0002: Ingest and validation

**Status:** Accepted · 2026-12-16 · Amended 2026-12-18 to collect all row errors before rejecting a run. Amended 2026-12-21 to accept scientific notation and clarify header uniqueness.

## Context
The assignment requires every eligible transaction to be classified as matched or unmatched. It leaves malformed inputs unspecified. Skipping a transaction could make its counterpart appear unmatched. Skipping a manual pin could change which transactions the engine pairs.

## Decision
**Ingest types the data but does not interpret it.**
- It reads CSV properly (`encoding/csv`, which handles quoted commas and newlines) and finds columns by header name, not position.
- It detects the record shape per file: 4 core fields, plus all 5 extended fields or none of them.
- Ingestion parses amounts, prices and FX rates as exact decimals (`shopspring/decimal`), never floats. Scientific notation is accepted because applying the exponent does not require rounding.
- After applying the exponent, amounts and prices may have at most two decimal places and FX rates at most six. Reject excess decimal places rather than rounding, even for trailing zeros. For example, `1.234e1` is valid money (`12.34`), but `1e-3` (`0.001`) and `1.230` are not.
- Business rules (`as_of` filtering, normalising emails or memos, checking pins against records) belong to the engine.
- Each transaction keeps its parsed timestamp for comparison and the original timestamp string for unmatched reports. Parsing loses the distinction between `12:00:00Z` and `12:00:00.000Z`. The remaining fields can be rendered from the typed values at the precision specified by the assignment.
- The assignment guarantees unique transaction IDs within each file. Ingestion checks for empty IDs and relies on [ADR-0003 A3](0003-assumptions.md#a3-transaction-ids-are-unique-within-each-file) for uniqueness.

### Validation and failure handling

Validate `ours.csv`, `theirs.csv` and `manual.csv` before starting reconciliation. Under [ADR-0003 A4](0003-assumptions.md#a4-reconciliation-requires-valid-inputs), any detected input error blocks the entire run.

- **Check each file.** If a file is unreadable, empty, uses the wrong delimiter or has an invalid header, report the file error and continue with the other files. Require unique column names after trimming whitespace, including names of ignored columns. Reject missing required columns and partial extended columns. A header alone means zero rows.
- **Check every readable row.** Report malformed CSV, incorrect field counts, empty IDs and conversion failures. Record the first error for each invalid row and continue with the next row the reader can identify. Under [ADR-0003 A2](0003-assumptions.md#a2-input-files-are-ready-for-processing), the same rules apply to a final row without a trailing newline.
- **Report errors together.** Write diagnostics to stderr in input file order and then by source line. Include the filename, starting line, affected field when known and reason. If any errors were found, exit non-zero before calling the engine or writing `report.json`.

## Consequences
- Operators can correct multiple rows in one pass. They must resolve input errors before receiving a reconciliation report.
- A row with several bad fields may reveal another error after the first is corrected.
- Compare decimals with `Equal` or `Cmp`. Reports use fixed decimal notation: two places for money and six for FX rates. They do not preserve exponent notation or leading zeros.
- Decimal place limits do not bound magnitude. A large positive exponent can produce a very large fixed-format value.
- Quoted fields can span lines. An unclosed quote can cause `encoding/csv` to consume the remaining lines as one malformed record, producing a single issue.
