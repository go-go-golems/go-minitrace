---
Title: "Workload audits: tokens, validation time, and completion claims"
Slug: work-audits
Short: "Run cached, identity-aware workload reports without treating timing or text matches as verdicts."
Topics:
- analysis
- query
Commands:
- query
Flags:
- archive-glob
- since
- until
- cache-mode
- query-diagnostics
IsTopLevel: false
IsTemplate: false
ShowPerDefault: true
SectionType: Tutorial
---

## Start with a bounded question

A workload audit measures recorded activity and then checks its consequences.
A token count cannot tell whether a feature works, and a command containing a
runner name is not necessarily a test execution. These embedded commands keep
usage accounting separate from heuristic classification and human review.

Convert the desired native sources first. Reconverting Claude sources preserves
message IDs and historical effort; older archives lack those fields.

```bash
go-minitrace convert claude-code --source-list sources.txt --output-dir archives
go-minitrace query commands workaudit workload \
  --archive-glob 'archives/active/*/*.minitrace.json' \
  --since 2026-12-26T00:00:00-05:00 \
  --until 2026-12-27T00:00:00-05:00 \
  --cache-dir ./analysis-cache --query-diagnostics --output json
```

The response window is inclusive at the start and exclusive at the end. A
response belongs to the timestamp of its first observed record, and its full
recorded usage is counted once. Tool records belong to their emission time;
measured duration is clipped at the end bound. A tool emitted before the start
is not included, even if it continued into the window. Missing timestamps are
reported and cannot be placed in a bounded window.

## Read the report correctly

`totals` groups native message IDs and takes component-wise maximum cumulative
usage within each response. `naive` sums row usage for comparison. When IDs are
absent, adjacent equal-usage rows are grouped heuristically; `heuristicRows`
makes that limitation visible. Reconvert for exact Claude accounting. Other
frameworks do not necessarily share Claude's usage semantics.

`effort` reports recorded settings, not inferred intelligence or causality.
`effortBySession` helps expose task confounding. Compare equivalent assignments
before claiming that one setting caused more testing or better results.

The four token components remain separate. `weighted` is a hypothetical
input-equivalent index: input + 5*output + 0.1*cache_read + 1.25*cache_creation.
It is not dollars, an invoice, or a provider-specific pricing claim. The report
includes the weight model so downstream users can replace it.

`toolStats` separates summed tool elapsed hours from interval-union hours.
The sum counts simultaneous workers separately; the union counts overlapping
wall-clock time once. Neither is process CPU time. Permission waiting, queue
waiting, and background handoff can affect native tool durations. Explicitly
blocked invocations are excluded from measured execution intervals; unknown
durations remain unknown. Purpose-category unions overlap and cannot be added
to get a day length.

`category` allocates a response equally across its distinct observable tool
purposes. No-tool responses have their own category. This convention reconciles
usage but does not establish the purpose of every generated token. Repeated
commands and long validation calls are candidates to inspect, not proof of waste.

## Supply a project profile without modifying the verb

Ticket references and nonstandard runners vary by project. The core recognizes
common test/build tools and offers explicit pattern overrides:

```bash
go-minitrace query commands workaudit workload \
  --archive-glob 'archives/active/*/*.minitrace.json' \
  --ticket-pattern 'PROJ-[0-9]+' \
  --validation-pattern 'python3 scripts/check-system.py' \
  --build-pattern 'tools/remote-build' --output json
```

Patterns use JavaScript regular expressions. They apply to recorded command
text and file paths, not all written source content. Shell classification is
conservative but incomplete: mixed commands, quoted remote wrappers and script
bodies may need review. `pgrep` and ordinary inspection segments mentioning a
test runner do not count as another invocation. Ticket matches suggest task
lanes; they do not establish exact per-ticket billing.

## Review completion claims

```bash
go-minitrace query commands workaudit claim-candidates \
  --archive-glob 'archives/active/*/*.minitrace.json' \
  --since 2026-12-26T00:00:00Z --until 2026-12-27T00:00:00Z \
  --output json
```

The command locates English-language completion statements and primary-session
operator feedback. It returns source session/turn references and marks text
truncation. It does not judge truthfulness or intent. Check a candidate against
commits, test records, deployment state and visible behavior. “Built,” “passed
in a simulator,” and “enabled for daily use” are different claims.

## Reuse the database

SQL and JS query commands default to automatic persistent caching. Repeated
commands with unchanged inputs reuse the normalized SQLite database. Explicit
JS `.cache(...)` calls override command flags; standalone library users retain
an uncached default. Use `--cache-mode none` to avoid persistence.

`--query-diagnostics` prints a compact record to stderr, leaving stdout valid
JSON. The workload result also includes cache mode/hit and phase measurements.
Fingerprinting still runs on a hit; only import/materialization is avoided.
Build milliseconds already include fingerprint/import milliseconds. Query
milliseconds exclude JS aggregation and output serialization.

## Troubleshooting

| Problem | Cause | Action |
|---|---|---|
| Heuristic rows are nonzero | Old or unidentified response records | Reconvert native Claude sources; disclose remaining gaps |
| Every command imports again | Explicit `.cache({mode: 'none'})`, changing sources, or no persistence | Inspect mode/hit diagnostics and source identity |
| Cache hit still takes time | Content hashing or large SQL/JSON reads | Inspect fingerprint/query timings; select only needed fields |
| Incomplete-query error | Row or cell limit reached | Narrow the archive set/window strategy or extend the reviewed query limits; do not publish partial totals |
| Many testing candidates are polls | Project wrappers exceed the simple classifier | Inspect commands, adjust the project pattern, retain uncertainty |
| Effort differences seem dramatic | Settings, task and time of day changed together | Use matched tasks before making a causal recommendation |

## See Also

- `go-minitrace help framework-metadata-mappings`
- `go-minitrace help js-api-reference`
- `go-minitrace help evidence-workflows`
- `go-minitrace help minitrace-schema`
