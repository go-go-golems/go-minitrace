---
Title: From workload counts to reviewable evidence and matched comparisons
Ticket: MINITRACE-AUDIT-EVIDENCE
Status: active
Topics: [analysis, performance]
DocType: design-doc
Intent: long-term
---

# From workload counts to reviewable evidence and matched comparisons

## 1. What the reader will build

The first workload-audit change answers how many distinct model responses occurred, what usage they recorded, and which tool operations were observed. This second change answers four narrower questions that those totals cannot answer: which records support a completion claim, which observations establish a detached process's lifetime, which classification policy produced a label, and which runs can reasonably be compared.

A transcript is a record of observations, not a complete record of the outside world. A sentence saying “deployed” does not establish which revision is running. A tool result saying that a process was started does not establish when it exited. Our design therefore introduces a versioned review manifest: a JSON document in which a reviewer or exporter supplies explicit claims, references, process observations, classification rules and run descriptions. The tool checks structure and consistency, resolves archive references when archives are supplied, and computes only quantities supported by those inputs.

This is a bounded implementation of all four follow-ups discussed after PR #37. It does not add a live process monitor, infer arbitrary shell process identifiers, fetch external evidence, or assign honesty scores. Native adapters can produce manifest observations in future, but this round makes the observation contract executable first. The user-visible result is an embedded `workaudit review` command and a fluent JS builder. Existing `workaudit workload` additionally accepts a named profile file.

## 2. Understand the current path first

A native adapter turns a provider transcript into `.minitrace.json`. The normalized archive contains sessions, turns and tool calls. `pkg/minitracedb` materializes these into SQLite. `pkg/minitracejs` exposes the database builder and query objects to Goja, the JavaScript interpreter. `pkg/minitracecmd/core` contains embedded command scripts; `cmd/go-minitrace/cmds/query` binds their fields to CLI flags and output rows.

The inherited branch is `feat/cached-workload-audits`, containing commits `33a1592` and `f31ca44`, PR #37. It already preserves Claude response IDs and effort, caches command databases, and provides workload and claim-candidate commands. The new branch will target that branch, not `main`, so reviewers see only round-two changes.

```text
review manifest + optional normalized archives
              |
              v
      workaudit review (embedded JS)
              |
              +--> cached read-only SQL -> record identifiers
              |
              v
       mt.workaudit() fluent builder
              |
              v
       pkg/workaudit pure Go analysis
              |
              v
  resolved/declared/missing links; process intervals;
  profile labels and fixture results; comparable run pairs
```

The Go package owns data validation and algorithms. The JS layer owns fluent composition and manifest file loading. The command optionally queries archive identifiers, then invokes the builder. There is no second SQLite schema and no mutable evidence database to synchronize.

## 3. A worked evidence example

Consider a claim `calculator-ready` whose statement says a calculator works on the laptop. Its references include a specific assistant turn, a particular test tool call, a commit identifier, and an operator-entered deployment record.

```json
{
  "version": 1,
  "claims": [{
    "id": "calculator-ready",
    "statement": "Calculator works on the laptop",
    "refs": [
      {"kind": "turn", "session_id": "s1", "turn_index": 4},
      {"kind": "tool", "session_id": "s1", "tool_id": "test-1"},
      {"kind": "commit", "locator": "revision-example"},
      {"kind": "deployment", "locator": "review/deploy.json"},
      {"kind": "enabled", "locator": "review/enabled.json"}
    ]
  }]
}
```

The command resolves the first two links against the supplied archives. Resolution means that the named record exists; it does not mean that the record's content proves the statement. The last three links are external declarations. They are retained and labeled `declared`, never `verified`. The analyzer does not open their locators, execute commands, or contact a network service.

A claim with a missing tool ID remains in the output with a `missing` link. Missing evidence must not delete the claim or be interpreted as evidence of deception. The output does not contain an automatically inferred `done` boolean. A reviewer must still judge whether the referenced test matches the acceptance criterion and deployed revision.

The persisted manifest cannot supply its own archive record inventory. That inventory is a separate input populated by the command's queries, or explicitly supplied by an embedding through `.records()`. An embedding is responsible for the provenance of those supplied identifiers.

References use `kind` values `turn`, `tool`, `commit`, `test`, `deployment`, and `enabled`. Archive references require a session identifier plus a turn index or tool identifier. External references require a nonempty locator. Duplicate claim IDs and malformed reference shapes are errors. Record resolution uses a composite key, because tool identifiers from different sessions are not necessarily globally unique.

## 4. Process observations, not guessed lifetimes

A process can outlive the tool invocation that launched it. We model its lifecycle as explicit timestamped observations. Every observation has a unique event ID, `session_id`, `process_id`, `run_id`, RFC3339 `at`, `kind`, and a nonempty `source` locator. `run_id` identifies a particular launch so that operating-system PID reuse cannot merge different processes.

Supported kinds are `start`, `poll`, `wait-start`, `wait-end`, and `exit`. Exit observations can include an integer `exit_code`. A poll is an observation, not a fresh start or a terminal event.

```text
00:00 start
00:02 wait-start
00:04 poll
00:07 wait-end
00:10 exit code 0

observed lifetime = 10 seconds
observed wait = 5 seconds
lifetime less explicit waits = 5 seconds (NOT measured CPU time)
```

Events are sorted by timestamp within `(session_id, process_id, run_id)`. Duplicate event IDs and contradictory transitions are rejected. A second start, nested wait, unmatched wait-end, or event after exit is not silently repaired. An exit without a start can still establish that an exit was observed, but lifetime remains unknown. A start without exit yields a running observation state, not a complete duration. A wait still open at exit is capped at that exit; without exit, its end remains unknown.

The report keeps poll count, known wait milliseconds, optional lifetime and optional non-wait milliseconds. Missing times are null, not zero. No extrapolation to the end of the audit window is performed. Process intervals are not added to existing tool intervals; they describe potentially overlapping phenomena.

Pseudocode:

```text
group by session/process/run
sort each group by timestamp, preserving input order for ties
for observation:
    check transition and update start, open_wait, exit, polls
    add only closed wait intervals
if start and exit:
    lifetime = exit - start
    non_wait = lifetime - known_wait
else:
    lifetime = unknown
```

## 5. Versioned classification profiles

The first workload command contains a general heuristic classifier and accepts extra regex patterns. Repeating those strings in scripts makes it difficult to tell which policy produced a report. A named profile groups ordered rules and fixtures into a versioned object.

```json
{
  "name": "go-tests",
  "version": 1,
  "rules": [
    {"id": "poll", "pattern": "^pgrep\\b", "category": "monitoring"},
    {"id": "test", "pattern": "^go test\\b", "category": "validation"}
  ],
  "fixtures": [
    {"command": "pgrep go test", "expected": "monitoring"},
    {"command": "go test ./...", "expected": "validation"},
    {"command": "custom-runner", "expected": "unknown"}
  ]
}
```

Profiles use Go regular expressions (RE2 syntax), not JavaScript expressions; lookaround and backreferences are not supported. Commands marked `truncated: true` remain unknown: a retained prefix is not a complete command. The workload integration sets this flag when its 12,000-character extraction limit is exceeded. All matching rule IDs are returned. The first matching rule determines the category, and multiple matches set `ambiguous: true`. No match produces the reserved category `unknown`, not “implementation” by default. Rule IDs must be unique. Fixture mismatch or an invalid regex rejects the profile before any command classifications are published.

The pure package supplies a small builtin profile for standalone review when commands are provided without a profile. The existing workload classifier remains the default for full tool-purpose reports. With `--profile-file`, the named profile replaces classification of Bash commands; non-Bash tools retain the existing tool-name classification. The report includes the selected profile identity and rule definitions. This is an explicit override, not a compatibility shim.

Fixtures establish behavior for named examples, not general classifier accuracy. They make a policy change reviewable and repeatable. They do not turn regex matching into a shell parser.

## 6. Comparing matched runs

A run description contains `id`, `pair`, `role` (`baseline` or `candidate`), `task`, `acceptance`, `environment`, `boundary`, `model`, `effort`, `source`, optional `accepted`, optional `elapsed_ms`, and optional four-component `usage`.

`pair` is an explicit reviewer-selected matching label. The analyzer does not match on similar task titles. Each pair must have exactly one baseline and one candidate. Task, acceptance criterion, environment and accounting boundary must be present and equal. Missing outcome, usage or elapsed time prevents a quantitative comparison. A rejected pair is still reported with reasons. Negative durations or usage values are invalid input rather than missing data.

For comparable pairs, report candidate-minus-baseline deltas for elapsed time and each token component, plus an elapsed ratio when the baseline is positive. Keep both accepted outcomes visible. A faster candidate that failed acceptance is not marked a winner. With a zero baseline elapsed time the ratio is null, not infinite. Model and effort are descriptors, not controlled experimental variables established by the tool.

This is a matched descriptive comparison, not a causal estimate. The reviewer may have omitted an environmental difference; repeated runs may have ordering effects. No p-values, cost estimates, automatic quality scores or overall model rankings are introduced.

## 7. Proposed API and file contracts

These examples are the API to implement; they are not claims that it already exists before this guide's upload.

```javascript
const mt = require('minitrace');

// A file is loaded once. Unknown JSON fields and wrong versions are errors.
const report = mt.workaudit().load('review.json').build();

// Compose data directly without using a file.
const classified = mt.workaudit()
  .profile({name: 'local', version: 1, rules: [
    {id: 'test', pattern: '^go test', category: 'validation'}
  ]})
  .commands([{id: 'cmd1', command: 'go test ./...'}])
  .doc({purpose: 'Demonstrate a tested local policy'})
  .build();

// Records are identifiers from an archive query, not external assertions.
const linked = mt.workaudit().load('review.json')
  .records({turns: [{session_id: 's1', turn_index: 4}],
    tools: [{session_id: 's1', tool_id: 'test-1'}]})
  .doc(summary => ({claims: summary.claim_count}))
  .build();
```

`load()` replaces the manifest data. Subsequent section setters replace only that section. `build()` returns fresh report data and performs no writes. `doc()` attaches JSON documentation, with callbacks evaluated at build time against a summary. The loaded file and effective builder manifest are bounded to 8 MiB, decoded strictly, and rejected if it contains trailing JSON. The result records a SHA-256 digest of loaded manifest bytes; it identifies that input, not the truth of its assertions. Section overrides are listed so that the digest is never presented as the identity of a modified effective configuration.

CLI examples:

```sh
go-minitrace query commands workaudit review \
  --manifest review.json --output json

go-minitrace query commands workaudit review \
  --manifest review.json --resolve-archives \
  --archive-glob 'archives/*.minitrace.json' \
  --output json

go-minitrace query commands workaudit workload \
  --archive-glob 'archives/*.minitrace.json' \
  --profile-file profile.json --output json
```

`profile.json` is also a version-1 manifest with a `profile` section. Runtime archive flags are already supplied by the inherited command runtime, including a default glob even when the user specifies none. Implementation testing exposed that default, so archive resolution is explicitly enabled with `--resolve-archives`. Without that switch, archive references are `missing`; external declarations remain declared. With it, read-only cached SQL supplies identifiers only. Query limits must reject incomplete evidence rather than falsely declaring references absent.

## 8. Implementation map

| File or package | Responsibility |
|---|---|
| `pkg/workaudit/` (new) | Strict typed manifest and pure evidence, lifecycle, profile and comparison algorithms |
| `pkg/minitracejs/workaudit.go` (new) | Fluent Goja object, bounded file loading, documentation callbacks and provenance |
| `pkg/minitracejs/module.go` | Export `mt.workaudit()` |
| `pkg/minitracejs/minitrace.d.ts` | Public request/result and builder declarations |
| `pkg/minitracecmd/core/workaudit/review.js` (new) | Manifest CLI and optional archive reference resolution |
| `pkg/minitracecmd/core/workaudit/workload.js` | Optional profile override for Bash classification |
| `pkg/doc/work-audits.md` | New command usage, schemas and limitations |
| `cmd/go-minitrace/cmds/query/workaudit_*test.go` | Catalog/runtime integration fixtures |

Start by reading the inherited `workaudit_test.go` fixture helpers, then `module.go`, then `workload.js`. No provider adapter or database schema change is necessary for this reviewed-manifest implementation. Do not claim native detached-process reconstruction is delivered by this scope.

## 9. Steps and acceptance evidence

1. Implement pure manifest validation and evidence/lifecycle analysis. Fixtures must cover missing references, same tool ID in different sessions, reused process IDs, out-of-order input, incomplete processes, exit-only observations, invalid transitions and unknown exit codes. Commit the coherent core after focused remote tests pass.
2. Implement profiles and matched comparisons. Test invalid regexes, duplicate IDs, overlapping rules, fixture failure, unknown commands, missing pair members, mismatched acceptance/environment, null outcomes, zero denominators and raw component deltas. Commit at the combined core boundary if it keeps the package coherent.
3. Integrate the fluent runtime and embedded command. Run end-to-end command fixtures with and without archives, rejected malformed manifests, and profile override. Smoke the embedded help. Commit the integrated ability and documentation.
4. Run the affected packages and vet remotely; use the inherited toolchain/cache workspace and avoid another full real-corpus import. The change does not alter response accounting or import policy. Run repository linters once at this boundary. Record exact diagnostics and narrow corrections if needed.
5. Update diary, tasks and changelog, inspect the PR diff against the parent, and open a stacked PR targeting `feat/cached-workload-audits`. Do not silently retarget to main while PR #37 is open.

This work does not change the device or require hardware validation. Synthetic observations are labeled fixtures; no new real-world completion or model-performance conclusion will be claimed from them.

## 10. Review questions and limits

A reviewer should look first for false certainty: an external locator labeled verified, a poll interpreted as an exit, a missing observation converted to zero, or a mismatched task pair included in aggregate results. Then check identity scope, strict decoding, complete-query handling and deterministic rule ordering.

The versioned manifest is intentionally small and explicit. It can be generated by future exporters, but it is not a new global event store, background daemon or statistical experiment framework. The implementation is complete when the contracts above can be exercised through the shipped command and tests, not when arbitrary old shell transcripts can be reconstructed without ambiguity.

## 11. Implemented handoff

The pure core is committed as `188d96f`; the integrated runtime, command, profile override and help are committed as `31673b6`. All affected packages passed remotely, as did vet, golangci-lint, the pinned Glazed analyzer and embedded-help smoke. The shipped CLI exercised all four sections of `testdata/workaudit/review.json`; its 10,000 ms lifetime, 5,000 ms wait and 0.8 elapsed ratio are synthetic acceptance values, not real-world measurements.

The implementation diary records two integration corrections: the default archive glob required explicit `--resolve-archives`, and reflected Go rows required stable ordinal keys rather than JS object identity. Both have regression coverage. Initial design delivery preceded implementation; this edition incorporates those tested corrections. There was no new hardware run or full-corpus import.

To begin, run the manifest-only example in section 7 using the checked-in fixture, then add a real archive and a reviewed reference with `--resolve-archives`. Compare the changed link status while retaining the caveat that record existence is not proof of a claim. The next review decision is whether future native exporters should populate process observations; no such exporter is claimed here.
