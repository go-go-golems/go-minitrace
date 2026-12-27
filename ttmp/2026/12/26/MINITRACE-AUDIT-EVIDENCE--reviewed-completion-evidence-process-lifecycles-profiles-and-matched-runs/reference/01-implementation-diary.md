---
Title: Implementation diary
Ticket: MINITRACE-AUDIT-EVIDENCE
Status: active
Topics: [analysis, performance]
DocType: reference
---

## Step 1: Publish the retrospective and establish the second-round contract

The first deliverable was the retrospective, before new implementation. I wrote
an append-only technical report in the public vault, reviewed its distinction
between records, responses, cache phases and evidence, and committed/pushed only
that new file. Existing vault changes were left untouched. Vault commit:
`2c8e145`.

The second-round guide then defined all four improvements as explicit evidence
transformations. The scope is reviewed manifests, not reconstruction of unknown
shell process lifetimes or automatic acceptance judgments. The guide was
uploaded before source implementation.

### Prompt Context

**User prompt (verbatim):**

```text
First,  write a detailed project report for the obsidian vault as a deep dive technical analysis blog post using a textbook writing style (no analogies, see skill).      
 Commit and push the bsidian vault when done (go-go-parc vault).   

---

then Ok, create a new docmgr ticket for this second round of improvements, and Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable.

Then implement, commit at appropriate intervals and keep a detailed diary as you work (using the diary format from the skill).

When done, open stacked PR
```

**Assistant interpretation:** Complete the report first, then design, upload,
implement and validate the four proposed follow-ups, and stack on PR #37.
**Inferred user intent:** Turn the audit's remaining evidence gaps into reusable
features with explanations and an independently reviewable diff.

### What I did

- Read vault/textbook instructions, runtime exports, inherited workload code,
  repository conventions and diary format.
- Published `PROJ - go-minitrace - Identity-Aware Workload Audits and Command
  Caching.md` in the dated vault folder, commit `2c8e145`, pushed successfully.
- Created `MINITRACE-AUDIT-EVIDENCE`, four tasks, and branch
  `feat/workaudit-evidence` from the PR #37 branch.
- Wrote the intern guide and separate author review note.
- Uploaded `/ai/2026/12/26/MINITRACE-AUDIT-EVIDENCE/MINITRACE Round Two Evidence
  and Comparisons Guide.pdf`; receipt contains `OK: uploaded`.

### Why

A typed review manifest exposes uncertainty instead of inferring outside-world
facts from phrases. A pure Go core supports deterministic fixtures and a thin
fluent JS API; cached archive queries resolve only named record identifiers.

### What worked

Vault push and guide cloud delivery both succeeded. Source inspection confirmed
that no adapter/schema change is needed for the explicitly supplied-observation
scope. Existing SQL query completeness checks can be retained.

### What didn't work

No failures observed in this step.

### What I learned

Tool IDs need session scope; process IDs additionally need launch/run scope.
Manifest record inventories must not be allowed to certify their own provenance.

### What was tricky to build

The hard boundary is semantic: resolved means a record exists, not that its
content proves a capability. Process observations and matched-run descriptions
remain reviewer/exporter inputs, with strict validation and explicit limits.

### What warrants a second pair of eyes

Check that the scope exclusions remain visible in CLI help and output, not just
in this guide. Review ambiguity, null durations and zero denominators carefully.

### What should be done in the future

Implement the pure core, then runtime integration, with focused remote tests.
Native exporters can be future work; they are not silently included now.

### Code review instructions

Start with the guide's worked example and `reference/02-design-review.txt`.
Then follow `pkg/workaudit` into the new Goja builder and embedded command.

### Technical details

The persisted version-1 manifest excludes the archive record inventory. Regex
profiles use Go RE2. Lifecycle identities are session/process/run triples.
The stacked PR base must remain `feat/cached-workload-audits` while #37 is open.

## Step 2: Implement the pure analysis core

The core now validates a versioned manifest and produces explicit link states,
process observations, profile classifications and matched-run comparisons.
The first coherent checkpoint passed focused remote package tests and was
committed as `188d96f` — Add explicit workload evidence and matched comparison
analysis core.

### Prompt Context

See Step 1 for the authored request. This step implements all four pure analysis
components before coupling them to the CLI or filesystem.

### What I did

- Added `pkg/workaudit/{audit,evidence,process,profile,compare}.go` and fixtures.
- Kept archive inventories outside the persisted manifest type.
- Scoped processes by session/process/run, preserving observations and unknown
  lifetime/exit fields.
- Added ordered RE2 rules, fixture gates, unknown labels and ambiguity reporting.
- Added pair eligibility checks and raw-component deltas without winner scores.
- Required all four usage fields when a usage object is supplied; omission is
  not interpreted as zero. Values must be nonnegative exact JS-safe integers.

### Why

Each mechanism needs a deterministic contract independent of provider adapters.
Strict input validation prevents malformed review data from becoming seemingly
precise evidence. A successful host test cannot certify a deployment locator.

### What worked

`bash scripts/01-check.sh core` passed on the approved remote build host after
the dependency correction. Receipt: `reference/05-core-tests.txt`.
No dependency or database schema changes were needed.

### What didn't work

The first test file imported testify, which is not a direct dependency here.
The remote command returned:

```text
go: updates to go.mod needed; to update it:
	go mod tidy
```

Rather than expand the module graph for assertions, I rewrote the test with
standard-library helpers. The failed receipt is `reference/04-core-tests.txt`.
No `go mod tidy` was run and no dependency files changed.

### What I learned

A familiar test package is not necessarily available in this repository.
Inspecting the existing assertion style would have avoided that first failure.

### What was tricky to build

An exit without a start establishes an observed exit but no duration. A failed
candidate can still be numerically comparable, provided its failed acceptance
is retained. Missing acceptance is different and prevents comparison entirely.

### What warrants a second pair of eyes

Check the process transition table and usage completeness rules. Source locators
remain assertions supplied by a reviewer/exporter, not verified contents.

### What should be done in the future

Integrate through one fluent builder and one manifest command, preserving query
completeness checks. Native provider event exporters remain outside this round.

### Code review instructions

Read `audit.go` for validation flow, then `process.go` and `compare.go`; run
`go test ./pkg/workaudit`. `audit_test.go` supplies concrete edge cases.

### Technical details

No hardware or full-corpus import was run. Commit hooks were suppressed to avoid
duplicating remote checks on the desk computer; repository hook configuration
was not changed. The later integration boundary runs vet and both linters.

## Step 3: Integrate the fluent API and embedded commands

The new `mt.workaudit()` builder loads bounded JSON, replaces sections fluently,
attaches static or callback documentation, and returns fresh reports. The
embedded review command optionally resolves archive identifiers through the
existing cached query path. Workload reports can use a versioned Bash profile.

### Prompt Context

See Step 1. This step makes the analysis available through the shipped CLI,
adds user-facing help and fixtures, and validates the integrated contract.

### What I did

- Added `pkg/minitracejs/workaudit.go`, TypeScript declarations and runtime tests.
- Added `workaudit review`, the profile-file option, and archive-resolution
  integration fixtures.
- Added `testdata/workaudit/review.json`, explicitly labeled synthetic, covering
  all four sections, plus a reproducible CLI smoke script.
- Kept truncated command prefixes unknown instead of classifying partial text.
- Listed overrides beside the loaded-manifest digest so its scope is explicit.

### Why

One thin builder and one review command avoid four almost-identical CLIs.
The pure package retains the semantics; the command adds only archive identifier
queries and the existing output pipeline.

### What worked

The corrected remote gate passed `pkg/workaudit`, all `pkg/minitracejs` packages,
`pkg/minitracecmd` and the query command tests; affected vet, golangci-lint, the
pinned Glazed analyzer, CLI build and embedded-help smoke all succeeded.
Receipt: `reference/07-corrected-integration-checks.txt`.

The rebuilt CLI analyzed the checked-in fixture: 10,000 ms lifetime, 5,000 ms
known wait, elapsed ratio 0.8, missing archive reference, declared external
reference, and monitoring/validation/unknown classifications. These are
synthetic acceptance values, not performance measurements.

### What didn't work

The first integration gate found two actual defects:

```text
TestReviewResolvesArchiveReferences: GoError: minitrace.db:
[source selection matched no archives]
TestWorkloadNamedProfile: ... "purposes":{"undefined":3} ...
```

The shared runtime supplies a default archive glob even when the caller did not
request archives. Testing array length therefore wrongly triggered database
construction in manifest-only mode. The correction adds explicit
`--resolve-archives`; the guide and help now explain this requirement.

The classifier keyed a JavaScript Map by objects returned from reflected Go
rows. Reaccessing those rows did not preserve JS object identity, so lookups
returned undefined. Stable row ordinals now connect classifier results to the
original query rows; identical command prefixes retain separate truncation
states. The original failure receipt is `reference/06-integration-checks.txt`.

### What I learned

Defaults from shared runtime sections are part of the command contract, even
when the new command does not conceptually require that subsystem. Reflected
Go values should not be used as stable JS identity keys.

### What was tricky to build

Profile validation must finish before classification is published. Missing an
explicit profile in a profile file must not silently select the standalone
builtin profile. Both behaviors have integrated regression tests.

### What warrants a second pair of eyes

Review the opt-in archive query path and truncation handling. The output says
what is supplied versus resolved; it must never imply external verification or
native process reconstruction.

### What should be done in the future

Keep exporters separate from this reviewed-observation core. No new model
experiment is justified by a synthetic comparison fixture.

### Code review instructions

Read `review.js`, `workload.js`'s profile override, the builder, and
`workaudit_review_test.go`. `scripts/01-check.sh final` is the bounded remote
gate; `scripts/02-smoke.sh` runs the shipped CLI on the synthetic example.

### Technical details

The final gate did not repeat the old full-corpus import or hardware tests.
The effective builder manifest shares the 8 MiB limit with loaded JSON; larger
reviews should be split deliberately rather than silently truncated.

## Step 4: Deliver the implemented guide and stacked PR

The integrated source was committed as `31673b6`; the guide, diary and validation
receipts were committed as `8f37ee7`. The implemented guide was uploaded under a
new name to preserve any annotations on the earlier design. PR #38 is open with
base `feat/cached-workload-audits`, whose PR #37 was verified still open.

### Prompt Context

See Step 1. This is the requested final publication, not another implementation
or measurement phase.

### What I did

- Uploaded `MINITRACE Round Two Implemented Guide.pdf` to
  `/ai/2026/12/26/MINITRACE-AUDIT-EVIDENCE`; receipt: `09-final-upload.txt`.
- Pushed the feature branch and opened
  https://github.com/go-go-golems/go-minitrace/pull/38.
- Kept the two pre-existing untracked logcopter files out of all commits.
- Retained the initial guide upload and failed validation receipts for review.

### Why

A stacked base isolates this round from the inherited cache/identity change.
New document names avoid replacing existing cloud documents and annotations.

### What worked

Both source milestones are pushed; the implemented guide returned `OK: uploaded`.
The final task list has concrete implementation, test and delivery evidence.

### What didn't work

No publication failures. The PR command warned about two uncommitted changes;
these are the explicitly preserved unrelated untracked files.

### What I learned

The tested opt-in archive behavior belongs in the final guide, not only in a
failure note. It is reflected in the delivered edition and CLI help.

### What was tricky to build

No additional implementation in this step. Publication did not rerun the old
real-corpus import or another broad test cycle.

### What warrants a second pair of eyes

Review #38 against its parent branch; do not evaluate the combined main-to-head
diff as though every inherited change belongs to round two.

### What should be done in the future

Review CI and merge #37 before retargeting/rebasing #38. This ticket remains open
for review; native exporters and causal experiments are not pending promises.

### Code review instructions

Start with the guide, then core commit `188d96f`, integration commit `31673b6`,
and the retained failing/passing integration receipts.

### Technical details

Remote validation covered the affected Go packages, vet, both linters and
CLI/help smoke. Git hooks were suppressed on publication to avoid duplicate
local builds; no hook configuration changed. Cloud delivery does not establish
physical device synchronization. CI results are separate from local evidence.


