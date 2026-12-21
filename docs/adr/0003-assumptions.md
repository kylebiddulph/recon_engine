# ADR-0003: Assumptions

**Status:** Accepted · 2026-12-16 · living record: add entries as they are agreed

## Context
The brief and examples leave some behaviour unspecified. Where we choose not to handle a case, we state it as a hard assumption. That makes our limits explicit and defensible, in line with the brief's "be honest about its limits".

## Assumptions

### A1. No one-to-many contention
**Assumption:** within a tier, each record has at most one candidate on the other side.
**Why:** it keeps the engine simple to build, test and explain. Searching for the best overall pairing is a different problem from the one the examples show.
**If broken:** the engine still produces a deterministic result using a simple fixed tie-break rule, to be chosen in the engine design. It does not look for the best overall pairing, so some records may end up unmatched when a better assignment existed.

### A2. Input files are ready for processing

**Assumption** — The caller supplies three complete CSV files when invoking `recon run`.

**Why** — The CLI receives file paths. The caller handles file delivery, and CSV syntax alone cannot reliably establish whether a transfer finished.

**If broken** — Normal file reading and CSV validation still apply. A partial file that ends on a valid record can pass validation, leaving missing transactions undetected.

### A3. Transaction IDs are unique within each file

**Assumption** — Each transaction ID appears at most once in its own file. Each side uses its own IDs.

**Why** — The assignment guarantees uniqueness within each file. Ingestion can convert rows independently without first counting IDs.

**If broken** — Ingestion accepts each otherwise valid row. A manual pin referencing a repeated ID would be ambiguous.

### A4. Reconciliation requires valid inputs

**Assumption** — The caller supplies transaction and manual records in the documented formats. A run with a detected input error cannot produce a complete reconciliation.

**Why** — The assignment gives no policy for malformed rows. A missing transaction or manual instruction can change the result for other records. Checking all three files lets the operator correct multiple rows in one pass.

**If broken** — Follow [ADR-0002](0002-ingest-and-validation.md#validation-and-failure-handling). Report every identifiable invalid row across all three files, then exit non-zero without producing a report.

### A5. Extended fields in automatic matches

**Assumption** — When both records have extended fields, exact and rule-based matches require equal currency and party email by default. They ignore quantity, price per share and FX rate. Manual pins bypass these checks.

**Why** — In example 3, one pair has identical amounts and timestamps but different currencies and emails. It stays unmatched. Another pair matches despite different FX rates.

**If broken** — These defaults may pair unrelated records or miss valid matches. To change which fields must agree, edit `required_matches` in `config.json` and rebuild.

### A6. Timestamp precision

**Assumption** — Input timestamps and the reconciliation cutoff are UTC timestamps with no more than nine fractional digits.

**Why** — Go represents timestamps to nanosecond precision. Within this limit, the engine can compare instants without losing fractional precision.

**If broken** — Go truncates fractional digits after the ninth. A transaction just after the cutoff may be included, or distinct instants may compare equal.

## Consequences
- Every assumption is restated in the README, under the limits section.
- A hidden scenario that breaks an assumption is a known limit to explain, not a bug to hunt.
