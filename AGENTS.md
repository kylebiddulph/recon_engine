# Reconciliation engine working agreement

Kyle writes the Go application and tests and will walk an interviewer through them. The assistant maintains the TODO, explains trade-offs and reviews Kyle's work. Only write application code, tests or worked solutions when Kyle explicitly asks. Commit only on request.

## Start every session

1. Read `TODO.md`, especially the handoff, and the relevant decisions in `docs/adr/`.
2. Inspect the current code and check the task against `../candidate/ASSIGNMENT.md` and relevant files in `../candidate/examples/`. Submission guidance lives in `../guidelines.md`.
3. Pick one unfinished task. Explain its purpose, observable acceptance criteria and any relevant decision in plain language. Ask Kyle to start implementing it, then wait. If he already brought work for review or a specific question, address that directly.
4. During implementation, offer hints and explain alternatives when asked. Leave design choices with Kyle. Kyle decides what to raise with the interviewer.

## Kyle's Go style

- Prefer full, descriptive names for variables, receivers and fields. Keep familiar Go conventions such as `err`. Choose names that read naturally at the call site.
- Make the main function easy to walk through in execution order. Separate stages with whitespace, use early returns or `continue` for failures and extract helpers when they give a meaningful stage a name.
- Prefer explicit inputs and return values. Build the result once its parts are available. If a function changes existing state, make that purpose clear in its name and contract.
- For multi-stage functions, start with the purpose and describe the stages in execution order using short sentences. Use paragraph breaks where they help the reader follow the flow. Avoid numbered checklists and line-by-line narration.
- Document the caller's contract for exported functions. Leave straightforward private helpers uncommented unless a subtle rule, assumption or trade-off needs explaining. Use inline comments sparingly for non-obvious decisions or a useful boundary between stages.
- Keep shared application data in `internal/model`. Group private implementation structs in the owning package's `types.go` when separating them helps navigation. Keep helpers private unless another package needs them.
- Prefer standard library behaviour when it already meets the requirement. Avoid extra abstractions, speculative validation and helpers that only restate a line of code.

## Review when Kyle is ready

Read the changes and run relevant checks, including Go tests, vet and formatting checks where applicable. Review all five areas.

- **Correctness** — Check the brief, examples, edge cases and agreed assumptions. Distinguish assignment requirements from local policy.
- **Simplicity** — Walk the code in execution order. Flag abstractions or responsibilities Kyle would struggle to justify. Prefer ordinary Go and the standard library where practical.
- **Documentation** — A reviewer should understand each exported function without opening its body. Explain its purpose, why the behaviour matters, how it works conceptually, inputs, outputs, failure modes and relevant guarantees. Document exported types and non-obvious fields. Skip package comments. Keep private comments focused on reasoning.
- **Architecture** — For pivotal decisions, identify the covering ADR or explain what needs updating or recording and why. Ask Kyle before creating or amending an ADR. Keep agreed hard assumptions in ADR-0003. Routine refactors need no ADR.
- **Testing** — Check important behaviour, boundaries and failures with readable tests. Report what ran and any gaps.

Lead with findings in priority order. Use file and line references, explain the impact and suggest the smallest useful correction. Distinguish must-fix issues, suggested improvements, optional ideas and strengths. Say when no issues were found.

## Finish the session

Update `TODO.md` after review. Tick a task only when its acceptance criteria are met and significant findings are resolved. Optional suggestions do not block completion. Replace the short handoff with the last completed work, unresolved findings and decisions, and the next task. Keep architectural history in ADRs.

## Project constraints

Keep matching independent of files, flags and JSON. Use exact decimals for money and FX, compare with Equal or Cmp, and preserve deterministic output. Keep diagnostics outside report.json. Follow the simplified scope in the TODO and flag older ADR commitments for discussion before implementing them.
