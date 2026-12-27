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

## Resolve evidence without claiming verification

`workaudit review` analyzes a version-1 JSON manifest. It does not fetch external
locators, reconstruct arbitrary shell processes or infer acceptance from prose.
A complete synthetic example is checked in at `testdata/workaudit/review.json`:

```bash
go-minitrace query commands workaudit review \
  --manifest testdata/workaudit/review.json --output json
```

Add `--resolve-archives --archive-glob 'archives/*.minitrace.json'` to resolve
session/turn and session/tool references. Without `--resolve-archives` those
references remain `missing`. Resolution is opt-in because the shared command
runtime already supplies a default archive glob, even when none was typed.
With archives, `resolved` means the identifier exists, not that its content
proves the claim. External `commit`, `test`, `deployment` and `enabled` locators
stay `declared`. The manifest cannot supply an archive record inventory.
The command rejects incomplete archive queries rather than treating omitted
records as missing evidence.

```json
{"version":1,"claims":[{"id":"ready","statement":"Reviewed capability",
 "refs":[{"kind":"turn","session_id":"s1","turn_index":4},
         {"kind":"deployment","locator":"review/deploy.json"}]}]}
```

Loaded and effective builder manifests are limited to 8 MiB; unknown fields,
unsupported versions and trailing
JSON are rejected. The result includes the manifest SHA-256 and a list of fluent
section overrides. The hash describes loaded bytes, not the truth of assertions
or an overridden effective configuration.

## Track explicitly observed process lifetimes

The manifest's `processes` array contains observations with `id`, `session_id`,
`process_id`, `run_id`, RFC3339 `at`, `kind` and a `source` locator. `run_id`
distinguishes launches even when the same process ID is reused. The supported
kinds are `start`, `poll`, `wait-start`, `wait-end` and `exit`; only exit accepts
`exit_code`.

Observations are sorted within each session/process/run. Duplicate event IDs,
nested waits, unmatched wait ends, repeated starts and observations after exit
are errors. A poll never supplies an exit. With both start and exit, output
contains `lifetime_ms`; otherwise it is null. `known_wait_ms` includes closed
waits and a wait capped by an observed exit. An uncapped wait remains open.
`non_wait_ms` is lifetime minus known waits, not measured CPU time. Unknown exit
codes stay null. Observations and source locators are retained in the result.

These are supplied reviewed/exported observations, not automatically extracted
native process history. The synthetic fixture produces 10,000 ms lifetime and
5,000 ms known waiting. Do not add those numbers to overlapping tool durations.

## Name and test a classification profile

The manifest can contain a `profile` with name, positive integer version,
ordered `rules` and optional `fixtures`. A rule has `id`, `pattern` and `category`.
A fixture has `command` and `expected`. Patterns use **Go RE2**, unlike the legacy
JavaScript pattern flags above. Unsupported regex syntax is rejected.

The first matching rule selects the category; all matching rule IDs are
reported and multiple matches set `ambiguous`. No match is `unknown`. Commands
marked `truncated: true` also remain unknown. Invalid fixtures prevent the
profile from being used. Fixture success is not a general accuracy guarantee.

```bash
go-minitrace query commands workaudit workload \
  --archive-glob 'archives/*.minitrace.json' \
  --profile-file profile.json --output json
```

Here `profile.json` is a version-1 manifest with an explicit profile. It overrides
Bash classification only; non-Bash tool labels stay unchanged. Profile diagnostics
cover Bash tools in the requested window, include ambiguity/truncation counts,
and retain the profile itself. Commands longer than the retained 12,000-character
prefix stay unknown rather than being classified from incomplete text.

## Compare explicitly matched runs

The manifest's `runs` array groups entries by `pair`. Each pair needs exactly one
`baseline` and one `candidate`. Each run has `id`, `source`, task, acceptance
criterion, environment, accounting boundary, model and effort descriptors. The
four matching fields (`task`, `acceptance`, `environment`, `boundary`) must be
present and equal. Missing `accepted`, `elapsed_ms` or `usage` prevents numerical
comparison and leaves reasons in the output. Supplied usage must include all
four components: `input`, `output`, `cache_read`, `cache_creation`.

Comparable pairs report candidate-minus-baseline deltas and an elapsed ratio
when its denominator is positive and its result finite. A zero baseline has a
null ratio. Negative or non-finite measurements are invalid, and token counts
must be integers representable exactly in JavaScript. Accepted/failed outcomes
remain visible; no automatic winner or causal effort conclusion is produced.
The checked-in fixture's ratio of 0.8 is synthetic, not a measured model result.

## Compose reviews in JavaScript

```javascript
const mt = require('minitrace');
const report = mt.workaudit().load('review.json')
  .doc(summary => ({reviewedClaims: summary.claim_count}))
  .build();
```

The builder also has `.claims(...)`, `.processes(...)`, `.profile(...)`,
`.commands(...)`, `.runs(...)` and `.records(...)` setters. `load()` replaces
manifest sections; later setters replace their own section and are recorded
as overrides. `records()` is a separate inventory supplied by the embedding;
its caller is responsible for provenance. `doc()` accepts JSON or a build-time
callback. Each build returns fresh result data and performs no writes.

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
