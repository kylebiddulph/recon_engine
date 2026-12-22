# ADR-0002: Ingestion and validation

**Status:** Accepted

## Context

Skipping a malformed transaction can make its counterpart appear unmatched. Skipping a manual instruction can change which records pair automatically. A partial report can therefore misrepresent valid rows too.

## Decision

Validate all three files before matching. Use `encoding/csv` to handle quoted commas and multiline fields. Look up columns by name and require unique names after trimming header whitespace, including names of ignored columns. Each transaction file must have either all five extended columns or none. A header alone represents zero rows.

Parse decimals without rounding. Apply any exponent before checking the scale: at most two decimal places for money and six for FX rates. For example, `1.234e1` is valid money (`12.34`), but `1e-3` and `1.230` are not. Keep each original timestamp alongside the parsed instant so unmatched records retain the input precision and spelling.

## Validation and failure handling

If a file cannot be opened or its header is invalid, continue checking the other files. For readable rows, collect the first error per invalid record, including a final record without a trailing newline. Report errors to stderr in file and source order. Any detected input error stops the run before matching or writing a report.

## Consequences

Operators can correct several rows in one pass. Fixing one field can expose another error in the same row. An unclosed quote can cause the CSV reader to treat several lines as one bad record. Decimal scale limits do not bound magnitude, so a large positive exponent can produce very large output.
