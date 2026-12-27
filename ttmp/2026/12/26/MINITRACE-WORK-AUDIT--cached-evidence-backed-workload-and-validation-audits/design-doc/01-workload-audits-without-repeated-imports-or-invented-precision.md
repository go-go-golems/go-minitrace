---
Title: Workload audits without repeated imports or invented precision
Ticket: MINITRACE-WORK-AUDIT
Status: active
Topics:
  - analysis
  - performance
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: Evidence-based design for cached workload commands and Claude usage identity.
---

# Workload audits without repeated imports or invented precision

## 1. The decision this work supports

A developer asked whether a day of operating-system work spent too much time testing and too many tokens producing little that could be used. Answering that question requires more than counting messages containing “test.” A command that checks whether a test process still exists is a poll, not another execution of the test. A model response can appear in several transcript records, each repeating the same token accounting. Several workers can wait at the same time. And a successful simulator check does not establish that a feature is enabled on the actual laptop.

This change gives go-minitrace reusable commands for that investigation, while removing repeated database imports from the ordinary JavaScript command path. It also preserves the Claude fields needed for exact response grouping and observational effort comparisons. It does **not** implement an automated judge of honesty, causality, productivity, or the necessity of individual tests.

The motivating audit lives in the separate F12 operating-system repository, ticket `F12-DAY-AUDIT`. Its frozen input contains 30 Claude sources, 2.90 GB of native JSONL, and one primary conversation with 29 children active in the selected local day. Preliminary native reconciliation found 18,861 distinct response IDs and 47,156 assistant records. These figures describe that snapshot, not a general property of Claude.

The user approved these deliverables before implementation: update this checkout safely from main; create and upload this guide; improve persistent caching and timing visibility, native identity/effort fidelity, and reusable audit commands; use the new binary to finish the F12 analysis. Further improvements require another scope confirmation.

## 2. Repository state and boundaries

`git fetch origin main` and `git merge --ff-only origin/main` established that the checkout was already current at `6a2f7a1`. Two untracked files, `pkg/nativeevidence/logcopter.go` and `pkg/queryplan/logcopter.go`, predate this work and are not owned by this ticket. They must not be removed, rewritten, or included in its commits.

This is a command-line and adapter change. The browser UI, cryptographic analysis, dependency upgrades, provider pricing, and laptop hardware tests are outside its scope. In particular, it does not authorize any new hardware experiments in the F12 project. Builds and large transcript imports run in an isolated directory below `~/f12-build/` on the approved build machine; only the resulting compact evidence comes back.

The codebase currently uses the installed Glazed interfaces and `--output json`. Newer general skills describe a different universal output contract; this ticket follows the actual dependency and nearby code rather than migrating the CLI as a side effect.

## 3. Understand the existing pipeline

A native transcript is a sequence of JSON records produced by a coding-agent harness. The Claude adapter reads that sequence and creates a minitrace archive. An archive is a JSON document containing session metadata, conversation turns, tool calls, and recorded events. It is not yet the SQL database.

The query engine turns those archives into SQLite tables. This process is called materialization: it creates the schema and inserts rows into `sessions`, `turns`, `tool_calls`, `events`, and related tables. Queries then read the normalized tables through a restricted SQL runner. The JavaScript command runtime uses Goja to run a registered verb, and exposes the same database through `require("minitrace")`.

```text
native Claude JSONL
        |
        v
pkg/adapters/claudecode/convert.go
        |
        v
.minitrace.json archive -- content fingerprint --> cache key
        |                                           |
        | cache miss                                | cache hit
        v                                           v
create schema + insert normalized rows        open existing SQLite
        |                                           |
        +------------------+------------------------+
                           v
             DBHandle / sandboxed query runner
                           |
                           v
             embedded JS workload or review verb
                           |
                           v
              structured result + diagnostics
```

There are two existing query entry points with different defaults. `query run` calls `NewArchiveQueryTarget` and selects automatic caching. The JavaScript builder constructor in `pkg/minitracejs/db_builder.go`, however, starts with `storage: memory` and `cacheMode: none`. The shipped examples call `.import(...).build()` without changing that setting. Each separate command therefore reconstructs the database.

That difference is the immediate performance problem. It is not evidence that SQLite query execution itself is slow. The F12 audit's first SQL receipt took about 38 seconds including input inventory, import, query, and output; that receipt alone cannot divide the time between phases. This design adds the missing measurements rather than asserting an unmeasured speedup.

### Source navigation

| Responsibility | Entry point |
|---|---|
| Claude record conversion | `pkg/adapters/claudecode/convert.go`, `claudeTurnMetadata`, `buildUsage`, `ConvertRecords` |
| Native signals and event metadata | `pkg/adapters/claudecode/signals.go` |
| Archive schema | `pkg/minitrace/schema.go` |
| Database cache identity | `pkg/minitracedb/cache.go`, `FingerprintFile`, `ComputeCacheKey` |
| Database construction and lifetime | `pkg/minitracejs/db_builder.go`, `DBBuilder.Build`, `DBHandle.Close` |
| Runtime defaults | `pkg/minitracejs/module.go`, `RuntimeSettings` |
| Structured command flags | `cmd/go-minitrace/cmds/query/runtime_section.go` |
| SQL and JS dispatch | `command_runtime.go`, `js_runtime.go` in the same directory |
| Embedded command discovery | `pkg/minitracecmd/core/`, catalog and asset tests |
| Query execution and completeness | `pkg/minitracedb/query.go`, `pkg/minitracejs/relational*` |

## 4. Preserve response identity before counting tokens

One provider response can contain several content blocks. Claude's native log can record those blocks separately while repeating their usage values. Counting every assistant row as a new API call is therefore wrong. In the motivating snapshot it inflated output-token accounting by 2.65 times.

The existing adapter retains per-record usage but drops `message.id`. A downstream heuristic can collapse nearby rows with identical token tuples, but that can merge two genuinely different responses with equal usage or split a response whose reported usage grew. The native response ID is the appropriate identity when present.

Preserve these fields in each converted turn's `framework_metadata`:

| Field | Source and meaning |
|---|---|
| `message_id` | `message.id`; identity of the provider response |
| `record_uuid` | top-level `uuid`; identity of the transcript record |
| `request_id` | top-level `requestId`, when present; retained provenance, not assumed equivalent to response ID |
| `effort` | top-level `effort`, unchanged |
| `per_turn_effort` | top-level `perTurnEffort`, unchanged |
| `reasoning_effort` | per-turn effort when recorded, otherwise the recorded effort; never inferred from prose |

The adapter must retain both effort fields when they differ. A per-turn field is the more specific observation; the audit should expose disagreement rather than erase it. Current session settings read from disk do not establish historical settings.

A concrete example illustrates response grouping. Two records with `message.id = "msg-A"` report output usage 40 and then 80. A different response, `msg-B`, also reports 80. Correct output accounting is `max(40,80) + 80 = 160`, not 200, and not 80. Input, cache-read, and cache-creation components use the same component-wise maximum within a response. This assumes records report cumulative usage; the report identifies this accounting convention.

```text
for each assistant record:
    preserve original usage on its turn
    if provider response ID exists:
        ledger[ID].usage = componentwise_max(old, record.usage)
    else:
        retain this record as an explicitly unidentified observation

session totals = sum(identified ledger) + sum(unidentified observations)
```

The adapter's aggregate metrics should use this ledger too. Otherwise the new workload verb would be right while session summaries remained inflated. Missing IDs are not guessed at conversion time. The workload command may offer clearly labeled heuristic grouping for old archives, but its output must report exactly how many rows used that fallback. Users who need exact totals should reconvert native sources.

No schema migration is required to add these metadata keys. SQL can read them through `json_extract(turns.raw_json, '$.framework_metadata.message_id')`. The auto-converter cache version must change because native inputs with unchanged bytes now produce richer materialized rows. Existing converted archives are not magically repaired by a new binary.

## 5. Make command caching ordinary and observable

### 5.1 Default and override policy

A command-scoped JS runtime should receive the same cache policy as SQL query commands: `auto` by default, with `--cache-mode none|memory|disk|auto` and `--cache-dir` available. An explicit `.cache(...)` inside a script remains a deliberate override. A standalone embedded `mt.db()` without CLI runtime settings should remain uncached unless its host or script asks otherwise; a library import should not unexpectedly start writing persistent files.

The four modes already exist:

- `none` constructs a fresh in-memory database for this handle.
- `memory` shares a database within the process; it cannot avoid imports across separate CLI invocations.
- `disk` opens a persisted SQLite cache.
- `auto` uses the existing in-process sharing and persisted cache path.

Cache validity remains content-based. Fingerprinting the archives still costs time even on a hit. Do not replace it with an mtime-only shortcut in this ticket. A source modification or converter/schema version change must invalidate the cache. The existing temporary-file build and rename installation path should remain intact.

### 5.2 Measurements and display

Add per-handle performance fields to `cacheInfo()`:

- fingerprint milliseconds;
- import/materialization milliseconds;
- total database-build milliseconds, including cache lookup/open;
- cumulative query milliseconds and query count;
- existing mode, hit, key, and path fields.

These measurements describe the current handle, not the original creation time of a shared cache. A cache hit has zero materialization time for that handle. Total build time includes fingerprint and import time, so these figures must not be added together as independent phases. Query timings cover database execution through the handle and do not include JavaScript aggregation or output serialization.

The new workload report includes compact diagnostics in its JSON. A command-runtime diagnostic option can print a compact structured record to stderr when the handle closes, after its queries finish. Stdout remains valid machine-readable output. This is more useful than silently leaving a large import in the middle of an apparently cheap command.

A controlled cold/warm pair is sufficient for this change: first command builds the cache, second command uses the same frozen sources. Check hit state, zero warm import time, unchanged analytical totals, elapsed wall time, and peak resident memory. Do not run a benchmark matrix or repeatedly tune numbers that do not change the decision.

## 6. Reusable audit commands

### 6.1 `workaudit workload`

This embedded JS verb opens one database and answers the related accounting questions together. It reports:

- distinct response usage, naive totals, and identity coverage;
- model and recorded-effort distributions;
- per-session task lanes and ticket-path signals;
- API usage allocated to observable tool-purpose categories;
- tool-call count, failed flags, blocked calls, missing durations, summed elapsed time, and interval-union time;
- long validation candidates and exact repeated command candidates;
- cache/import/query diagnostics.

The planned CLI accepts an optional RFC3339 start and end, with an inclusive start and exclusive end. An absent bound means unbounded in that direction. Normalize offsets before comparison. Retain original turn indexes in evidence so a reviewer can reopen the source. Workload attribution must not depend on writing the private reasoning content into a report.

Ticket-path matches are a discovery signal, not precise cost attribution. A worker may spend the morning on Wi-Fi and the afternoon on Bluetooth. The command should retain the session's complete usage and show both ticket signals. A reviewer can label that lane “Wi-Fi and Bluetooth”; assigning every token to whichever ticket name appeared most often would be invented precision. Exact per-ticket splits need explicit task boundaries or reviewed annotations.

A response that calls tools from two categories divides its token accounting equally between the distinct categories. That is an allocation convention, not proof that half of its generation was spent on each task. Responses with no tools stay in a separate category. Category totals must reconcile to the response ledger.

### 6.2 What “testing time” can mean

The native tool duration is the interval from emission to result. It can include permission waiting, process scheduling, lock acquisition, and the first part of a background job. It is not necessarily CPU runtime or the complete runtime of the process.

For intervals `[start,end)`, compute both their sum and their union. If two workers wait from 10:00 to 10:10, the sum is 20 worker-minutes and the union is 10 elapsed minutes. Neither establishes 20 minutes of operator delay. Clip intervals to the requested window and exclude calls explicitly blocked before execution from execution-time totals.

```text
sort intervals by start
current = first interval
for each next interval:
    if next.start <= current.end:
        current.end = max(current.end, next.end)
    else:
        total += current.end - current.start
        current = next
add the last interval
```

Command classification must be conservative. `python3 host/benchtest.py store` is a runner candidate. `pgrep -f "python3 host/benchtest.py store"; sleep 5` is monitoring. `grep benchtest.py README.md` is inspection. A heredoc that writes a test script is authoring. Mixed shell commands and remote wrappers remain imperfectly understood; retain the actual command and mark classifications heuristic. Repeated identical commands are candidates for review, not automatically waste: code, inputs, or failures may justify them.

The F12 project's own timestamped laptop logs provide a stronger, separate measurement of occupied validation time. That project-specific parser stays in its ticket rather than becoming a hard-coded part of go-minitrace.

### 6.3 `workaudit claim-candidates`

This verb locates public completion statements and operator feedback, with session ID, turn index, timestamp, and bounded content. It filters tool-result carriers and obvious injected coordination messages. Child assignments are not mislabeled as operator complaints.

Its result says `completion-claim` or `operator-feedback`, never `deceptive`. A reviewer must compare the statement to a commit, test record, deployment state, or visible behavior. “Built,” “passes in the simulator,” “runs on the laptop,” and “enabled for daily use” are different claims. The command helps find the relevant text; it does not decide intent.

## 7. API examples and implementation sequence

The normal command author should be able to write the following without accidentally forcing a new import on every invocation:

```js
const mt = require("minitrace");
const db = mt.db()
  .sources(mt.sources().runtimeArchives().build())
  .import({autoConvert: true, strict: true})
  .limits({maxRows: 200000, maxCellBytes: 20000})
  .build(); // command runtime supplies cache policy
try {
  const result = db.execute(mt.sql`
    SELECT session_id, turn_index, output_tokens
    FROM turns WHERE role = 'assistant'
    ORDER BY session_id, turn_index
  `.build());
  if (result.error || !result.complete) {
    throw new Error(result.error || "Incomplete evidence");
  }
  return {rows: result.rows, database: db.cacheInfo()};
} finally {
  db.close();
}
```

This SQL is an illustration of completeness handling, not a correct token sum. The workload verb adds the identity grouping described earlier.

Implementation order:

1. Preserve native IDs and effort metadata; correct Claude aggregate usage and add focused fixtures. Bump auto-converter cache identity.
2. Pass command cache policy through runtime settings to the builder; add per-handle timings and diagnostics. Preserve explicit uncached modes.
3. Promote the two F12 prototype commands into embedded `core/workaudit/` commands, replacing audit-only metadata with native adapter fields and adding reusable time-window controls.
4. Add synthetic command tests for response identity, interval overlap, blocked results, unknown durations, polling, and claim provenance. Update embedded help and mappings.
5. Build once after the coherent feature boundary, run relevant tests, then use the new binary on the frozen F12 sources. Compare all usage components with the independently recovered native ledger and record any explained boundary differences.
6. Finish the F12 review using that binary. Do not turn this implementation ticket into a new open-ended optimization project.

## 8. Validation and failure handling

The tests must establish behavior, not merely compile the new code. Native fixtures should include two records for one response, two distinct responses with equal usage, missing IDs, effort recorded only on a turn, and differing session/per-turn effort. Database tests should cover a cold miss, a warm hit, explicit `none`, changed source invalidation, and nonzero query counts. Command fixtures should exercise overlapping intervals, an interval crossing the window boundary, blocked tools, missing duration, and polling commands containing runner names.

Run the affected adapter, database, JavaScript runtime, and command packages together at the milestone. Smoke the installed help, command discovery, and one cold/warm workload report. Broader build/vet checks belong at final integration, not after every small edit. Failures are logged with their exact diagnostics; fixes should address the cause rather than repeatedly rerunning the whole suite.

Two particularly important errors must stop result publication:

- A query envelope reports truncated rows or cells. Do not silently publish partial totals.
- Native and normalized token ledgers disagree without an explained difference in response identity or time boundaries.

A warm query can still be expensive if it scans large JSON columns or returns huge payloads. The first response should be to inspect its plan and select only needed fields, not to disable correctness checks. Incremental native ingestion, persistent daemon sessions, generic shell parsing, pricing APIs, and automatic ticket attribution remain future proposals requiring approval.

## 9. Expected result and acceptance

The improvement is complete when the new binary can run the workload report twice against the same frozen inputs, reuse the database on the second call, expose the relevant timings, preserve native Claude IDs and recorded effort without a sidecar recovery pass, and produce reconciled accounting plus reviewable claim candidates. The intern should be able to repeat that workflow from the CLI and explain why its numbers do not establish that all tests were waste or that a model intentionally deceived its user.

## 10. Implemented result and handoff

Implemented in commit `33a1592`. The original guide was uploaded before source
changes. The final code preserves native IDs/effort, corrects Claude aggregate
usage, passes cache settings into both command runtimes, exposes phase timings,
and embeds the two `workaudit` verbs. The standalone library default remains
uncached. Project-specific ticket/test/build patterns are CLI options; no F12
prefixes or laptop-log parsers are embedded.

On the frozen real corpus, the cold command took 83.39 seconds and the warm
command 14.17 seconds. Import time fell from 69.24 seconds to zero; fingerprint
time remained about 1.8 seconds and four queries about 5.4 seconds. The maximum
resident set fell from approximately 3.18 GiB to 1.48 GiB. This is one observed
cold/warm pair, not a general benchmark promise.

The independent native ledger and both command runs agree on all four token
components. The final response count is 18,859 rather than the preliminary
18,861: two responses began just before midnight. The command assigns full
response usage to the first record, rather than counting whichever records
happen to fall inside the window. This correction is recorded, not hidden.

Validation: the full Go test suite and `go vet` passed; focused native identity,
cache invalidation, interval clipping and claim-provenance fixtures passed;
`golangci-lint` and the repository's pinned Glazed analyzer passed. A named-return
lint failure was repaired by separating cache construction from timing assembly.
The subsequent rebuilt binary was used for the final audit command. No new
hardware tests were run.

For an intern, begin with `go-minitrace help work-audits`, then run the embedded
`workaudit workload` command with explicit time bounds and a cache directory.
The implementation diary and `results/` hold compact validation receipts. Raw
F12 transcript-derived results remain in the private F12 investigation, not in
this repository or the shareable gist.

Cloud upload proves delivery of this document, not physical device sync. The
remaining decisions are operational: whether to adopt the proposed effort
policy and how to prioritize the next three visible F12 outcomes. They are not
unimplemented parts of this tool change.
