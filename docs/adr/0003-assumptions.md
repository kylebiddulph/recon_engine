# ADR-0003: Assumptions and matching policy

**Status:** Accepted

## A1. Candidate contention

Within each automatic pass, visit our records in input order and take the first unused qualifying record in the other file. Sorting happens after selection so display order cannot change a pairing. This greedy rule is deterministic for fixed inputs, but reordering rows can change the result. It does not guarantee the closest pairing or the most matches.

## A2. Input files are ready for processing

The caller supplies three complete UTF-8 CSV files without a byte order mark. The reader does not strip a byte order mark or verify delivery. A truncated file that ends on a valid record can pass validation.

## A3. Transaction IDs are unique within each file

The same ID can appear on opposite sides. Within a side, the engine relies on unique IDs rather than counting occurrences. A repeated ID makes manual lookup ambiguous.

## A4. Reconciliation requires valid inputs

A missing row can change other matches. Reject the entire run on any detected input error rather than silently dropping records. [ADR-0002](0002-ingest-and-validation.md#validation-and-failure-handling) describes which errors the CLI reports.

## A5. Extended fields in automatic matches

[Example 3](../../testdata/examples/example_3_multi_party_currency/) leaves a pair with different currencies and emails unmatched but accepts a pair with different FX rates. The default policy therefore requires equal currency and party email when both records are extended. Comparisons are case-sensitive. Quantity, price per share and FX rate need not agree. If either record has only core fields, skip extended comparisons.

## A6. Timestamp precision

The caller supplies UTC timestamps with at most nine fractional digits. Go compares instants at nanosecond precision. It truncates further digits, which can turn distinct timestamps into an exact match or include a record just beyond the cutoff.

## A7. Manual pins reference distinct, existing records

Each pin must identify one record on each side in the full inputs. No ID may appear twice on its own side of the pins. The CLI checks for empty IDs but does not validate references or conflicts. The engine skips a pin if either record is unavailable.

Apply the cutoff before pins. A pin consumes both records only when both are eligible. Otherwise the eligible partner remains available for automatic matching. A valid manual pairing overrides amount, time and extended-field differences.

## A8. Output is separate from input

The caller must choose an output path distinct from every input. The CLI writes after reading the files and does not check for path collisions. Reusing an input path overwrites that file.
