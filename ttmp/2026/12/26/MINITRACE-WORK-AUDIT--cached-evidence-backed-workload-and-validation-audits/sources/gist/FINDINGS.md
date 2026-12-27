---
Title: Where the day went and how to deliver Glimmung faster
Ticket: F12-DAY-AUDIT
Status: active
Topics:
  - tooling
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: A day-bounded audit of Claude usage, testing, delivered work, and effort settings.
---

# Where the day went and how to deliver Glimmung faster

## 1. The answer

**Your concern is justified, but “most tokens went to useless testing” is not established.** The day produced substantial working software. It also produced too much simultaneous work, a long validation queue on one laptop, repeated monitoring, tests whose substitutes missed real integration failures, and features that were built but not yet enabled or usable. Those are different problems and need different remedies.

The strongest quantitative findings are:

- **18,859 distinct provider responses**, with **26,364,579 output tokens**, **147,510,488 cache-creation tokens**, **4,727,081,390 cache-read tokens**, and **39,810 uncached input tokens**.
- **6 hours 51 minutes 37 seconds of recorded laptop validation occupancy, a lower bound**, from 70 completed timestamp pairs in committed logs. This includes setup; other tests do not have usable matching timestamps, so it is a lower bound, not the complete total.
- **30 active conversation sources:** one coordinator and 29 child sessions. Parallel work increased throughput, but also created more work ready for the single laptop than the operator could see or try.
- **About 24% of the hypothetical weighted usage index is associated with waiting/monitoring commands.** This is an opportunity to reduce polling, not a finding that every status check was wasted.
- **xhigh accounts for about 79% of the weighted index.** However, high, xhigh and medium mostly occupy different portions of the day and different tasks. The evidence does not show that xhigh caused overtesting.

My recommendation is to change the work contract before making a blanket model downgrade: one visible outcome, an explicit acceptance test, a stop condition, and no extra measurement unless it changes a named decision. Use medium for bounded routine work, high for substantial debugging, and xhigh only for a specific difficult question. Treat that effort policy as a controlled trial, not a conclusion proved by this day.

There is evidence of inadequate tests and premature readiness, but the reviewed material does **not** establish deliberate deception or deliberate withholding of capability. Several messages explicitly retract a passing result, say a feature is off, or distinguish simulation from hardware. We should fix verifiability rather than infer intent from an unsatisfactory result.

## 2. What this project is trying to deliver

Glimmung is a small operating system for the Framework Laptop 12. The kernel supplies memory isolation, scheduling, device access and messages. Services run outside the kernel, mainly in QuickJS, with C programs for libraries such as SQLite. A browser-based desk exposes those services. The book explains the hardware and the smallest implementation that proves it works.

This distinction matters to the audit. A new language runtime, a correct graphics command list, and a lower idle power number are genuine technical results. They are not automatically the same as a person opening a working application on the laptop. The roadmap values both hardware knowledge and reliable services; the later priority rule additionally requires usable results while the operator is present.

```text
the operator's desired result
        |
        v
coordinator: choose a milestone and acceptance evidence
        |
        +--> worker: code, guide, software checks
        +--> worker: another subsystem
        +--> worker: another subsystem
                     |
                     v
             integration into main
                     |
                     v
        one laptop: load, run, observe, enable
                     |
                     v
           the operator can actually try it
```

The important constraint is at the bottom. Twenty workers cannot create twenty independent laptop test stations. A large amount of completed implementation can accumulate before a visible outcome arrives. Reporting the number of commits or workers does not reveal this queue.

Read the project roadmap first: `ttmp/2026/12/24/F12-ROADMAP--where-the-project-is-going/design-doc/01-roadmap.md`. `HANDOFF.md` distinguishes enabled features from features still waiting for tests or operator participation. The audit uses the repository state at cutoff commit `cdd2fe19578a91391835f24deb23b154ea64c9c0`; later fixes are not credited retroactively.

## 3. Scope, identities, and what a token means

### 3.1 The actual day

The machine's local date was December 26 when the request arrived. This report covers **2026-12-26 00:00:00 through 20:49:44 America/New_York**, or **05:00:00Z through 01:49:44Z the next UTC day**, with the end exclusive. It is the whole elapsed local day at the audit cutoff, not the future hours until midnight. Pi activity in this investigation is not included in the Claude totals.

Discovery used activity timestamps, not session start dates, because the primary Claude conversation began on December 24. Its child files were independently checked for relevant activity. Source snapshots and their hashes are in `results/source-manifest.json`; the native bytes remain in ignored `out/day-audit/` and on the approved build machine. They are not in the shareable gist.

### 3.2 A response is not a transcript row

Claude can write several records for one provider response. Their token fields repeat or grow as that response is recorded. The first analysis therefore recovered native `message.id` values and checked them against the normalized archive. The improved adapter now preserves those IDs directly.

For each response ID, take the maximum recorded value of each cumulative usage component, then sum responses. For example, a response reported first as 40 output tokens and then as 80 contributes 80, not 120. A different response with 80 tokens contributes another 80 even though its usage tuple is identical.

```text
record A1: message A, output 40
record A2: message A, output 80
record B1: message B, output 80

correct response total = max(40,80) + 80 = 160
```

Naively summing rows in this dataset inflated output-token accounting by **2.65 times**. All final totals use native identities; the final command reports zero heuristic assistant rows. The independent reconciliation is `results/native-v2/reconciliation.json`.

There is one small but important correction to the preliminary figures. The initial windowed-record analysis counted 18,861 responses. Two had begun at 23:59:54.556 and 23:59:59.145 on December 25, then continued past midnight. The final command assigns a response by its first observed record, so it excludes those two responses and their 2,191 output tokens. Both definitions are explainable; only one is used in the final totals.

### 3.3 Separate four kinds of usage

| Component | Final quantity | Interpretation |
|---|---:|---|
| Uncached input | 39,810 | Input recorded outside the two cache categories |
| Cache creation | 147,510,488 | Input written into the provider's prompt cache |
| Cache read | 4,727,081,390 | Previously cached context processed again |
| Output | 26,364,579 | Recorded generated output; not necessarily just public prose |

Cache reads are about 96.45% of raw token volume. That does not mean 96.45% of billed cost, and it certainly does not mean that billions of new words were written. Large contexts are repeatedly processed by many responses. The dataset does not provide a verified invoice or subscription marginal cost, so this report does not invent a dollar total.

For ranking lanes, the tables use a disclosed **input-equivalent index**:

`input + 5 × output + 0.1 × cache_read + 1.25 × cache_creation`.

Those are illustrative relative weights, not an asserted provider tariff. Under this model, cache reads are about 60% of the total, rather than 96%. Raw component totals remain available so another cost model can be applied.

## 4. Where the tokens went

The final table in Appendix A contains all 30 lanes. A lane is a session with a reviewed task description. Some workers changed tickets during the day; those rows name multiple tickets instead of pretending every token can be assigned to one ticket. The coordinator's row includes integration, communication, hardware work and reporting across the project.

The largest allocations were:

| Lane | Output tokens | Cache-read tokens | Weighted share |
|---|---:|---:|---:|
| Coordinator / integration / laptop | 1.89 M | 760.43 M | 13.0% |
| Wi-Fi and Bluetooth | 2.09 M | 311.04 M | 7.1% |
| 3D engine and initial motion work | 1.60 M | 271.73 M | 6.1% |
| Linux guest and self-build | 1.58 M | 291.99 M | 5.9% |
| OpenGL and GLSL | 1.59 M | 244.50 M | 5.3% |
| Display and monitor | 1.50 M | 246.90 M | 5.2% |
| Go and Go build support | 1.47 M | 248.26 M | 5.0% |
| Scheme and binaries | 1.41 M | 239.21 M | 4.9% |

This is broad investment in roadmap work, not a day spent solely running tests. It is also a lot of breadth. Go, Scheme, Lisp, Linux guest work, Linux applications, graphics, media, display, power, sleep, Bluetooth and input were all advancing. Even successful work in each lane makes integration and user-visible completion harder when the same laptop is the acceptance point for all of them.

Token allocation by command purpose tells a different story. The final generic classifier, with an explicit F12 runner profile, associates roughly 24% of the weighted index with waiting/monitoring, roughly 23% with shell-based authoring, and a large additional share with inspection. Directly recognized validation-launch responses are only around 1.3%. **That is not a claim that testing consumed only 1.3%:** test scripts can be authored through shell commands, hardware tests can run through generic Python wrappers, and the responses interpreting their output appear in inspection or monitoring.

The classifier exists to find expensive episodes, not to turn all activity into a definitive productivity score. In particular, this project writes much of its code through Bash and Python edits. Counting only native `Edit`/`Write` tools would falsely conclude that almost no implementation occurred.

## 5. How much time testing occupied

### 5.1 The strongest measurement: committed laptop logs

The common runner in F12-BENCH, `scripts/40-night.py`, acquires the laptop lock before writing a dated `begins;` line. Its `Run.program()` writes a clock time and exit code when the child program finishes. `scripts/71-one-program.py` uses that mechanism for individual ticket scripts.

`09-hardware-intervals.py` reads those logs from the cutoff Git revision. It pairs compatible starts and exits, clips them to the analysis window, and computes both the sum and the interval union. Across 255 dated log files, it finds **70 complete intervals totaling 6.8603 hours**. Their union equals their sum: these matched runs did not overlap.

That is **32.9% of the 20-hour-49-minute observation window**, as a lower bound on recorded validation occupancy. It is not a percentage of human working time: much of it happened overnight. Logs without matching timestamps, manual investigations and several afternoon runs are not counted by this parser.

The longest matched intervals show why “testing time” needs interpretation:

| Recorded activity | Minutes | Assessment |
|---|---:|---|
| An hour with fast Wi-Fi | 62.2 | A stability gate for a new default; not automatically waste |
| Remaining multiprocessor random-load run | 51.1 | Correctness evidence after a thermal interruption |
| Video engine versus processor comparison | 43.1 | Energy/performance experiment, not ordinary regression checking |
| Second comparison round | 33.6 | Needs its changed condition or decision stated explicitly |
| Film on several processors | 17.1 | Integration/performance comparison |
| Third engine/processor round | 16.4 | Review marginal information before scheduling another round |
| Long idle-power comparison for SMP | 14.1 | Establishes a narrow no-regression result; does not prove deep idle behavior |

The intervals and line references are in `results/hardware-intervals.json`. The report does not label all seven as unnecessary. A long test is justified when it establishes a needed safety or correctness property. The failure is allowing the queue to grow without checking which decision each next run can change.

### 5.2 Tool elapsed time measures something else

A Bash tool's duration runs from invocation to recorded result. It can include a permission check, waiting for a resource lock, a sleep, or the first 180 seconds of a process that is then put in the background. Summing these values across 29 workers can exceed a day without any arithmetic error.

The final classifier recognizes 361 direct validation candidates with about **3.89 summed worker-hours** and **3.27 union hours**. Waiting/monitoring totals over **62 worker-hours**, overlapping heavily. These are not additional hours to add to the 6.86 laptop hours. They describe different, overlapping observations of the same work.

An early classifier mistakenly treated this command as a new test:

```sh
pgrep -f 'python3 host/benchtest.py --no-build store'; sleep 5
```

It is a poll. That mistake was corrected and retained in the diary. It is a useful warning against deriving a headline from raw keyword counts. The final command exposes its classification patterns, missing durations and blocked calls so another reviewer can challenge the result.

## 6. What was consequential, and what remained unfinished

The right unit of achievement is a proved capability, not a commit. The repository has 1,251 non-merge commits in the captured day history. A deliberately coarse path classifier finds 511 touching a production-code path and 740 not doing so; many commits overlap code, tests and documentation. That count does not price their value. Documentation is one of the project's two intended outputs, and a correct hardware explanation is not wasted because it contains no kernel code.

### 6.1 Working results with concrete evidence

**Linux application windows were real.** `notes/hw-runs/2026-12-26-cycle50-a-linux-window.txt` records matching output for the words and threads programs, a calculator window after 0.13 seconds, and point-for-point image agreement with Linux. At rest, the calculator made zero calls and drew zero pictures in ten seconds. That is a usable architectural capability, not simply a compile success.

**Go services were real.** The generation-149 log, `2026-12-26-cycle50-gen149-go-on-the-laptop.txt`, records a Go service answering at 25.5 microseconds, compared with 28.2 for JavaScript and 15.4 for C. It includes goroutines, locks, stack growth, faults and timers, and ten idle minutes with no wakeups from the service. Those results justify saying the runtime port works on the laptop. They do not make every Go compiler workflow complete.

**Multiprocessor idle behavior acquired useful evidence.** `2026-12-26-cycle50-P1-the-long-form.txt` records +0.005 W with margin 0.008 W and rejects samples disturbed by network activity. The same log shows C2 occupancy, not deep C8/C10 residency. The narrow conclusion is valuable; claiming a universal idle-power result would not be.

The motion, language, browser and storage lanes also have substantial evidence in the ticket and hardware history. This review does not independently rerun all of those tests or certify every capability. The detailed per-lane usage table identifies where a deeper outcome audit would be most valuable.

### 6.2 OpenGL was not finished at the cutoff

The log `2026-12-26-cycle50-3d-c-opengl.txt`, at 20:42:38, records correct desk drawing and completion of an OpenGL command without an engine fault. It then records **4,096 of 4,096 fill pixels wrong** and stops with exit 1. Command completion was not rendering correctness.

That is a consequential partial implementation—Mesa, shader compilation, command construction and service integration—but not working OpenGL graphics. A status report must retain that distinction. Later repairs cannot change the cutoff assessment.

### 6.3 Bluetooth tests missed a real integration failure

F12-BLUETOOTH's diary, step 28, records that the service's database substitute accepted an input shape that the real SQLite service did not. The real database expected a list of statements shaped as `[sql, values]`; the Bluetooth code passed bare statement text. The service therefore had no tables, despite passing substitute-based checks.

The repair commits are `05634c4` and `d75aab2`. The diary records the real diagnostic, `malformed JSON`, and a stricter substitute that reproduces it. A later simulator experiment with the real database fails with the old input and succeeds with the repaired one. This is strong evidence of an inadequate integration test, not evidence that additional repetitions of the old test would have helped.

The practical lesson is to test the boundary that can be wrong. One real service-to-database round trip would have been more valuable than many successful tests against a more permissive substitute. “No devices are paired” must also be distinguishable from “the pairing database could not be opened.”

### 6.4 A passing benchmark was not a reliable answer

`2026-12-26-cycle50-plain-packed-repaired.txt` shows three boot-related variants. The reported changes for the first 30 services were +10.0 and +10.1 ms; the completion time of the last service varied widely. The log printed a passing P9 verdict. The coordinator subsequently told the operator that the verdict meant nothing because the same kernel's endpoint varied by hundreds of milliseconds, and that compression would be retained for its roughly 2 MB size reduction anyway.

The useful decision was whether packing was worth its boot cost. Once the size reduction was necessary and the noisy measurement could not reverse that decision, another fine-grained run had little value. The corrective action is not “never measure”; it is to write down the decision, uncertainty tolerance and stopping condition before consuming another laptop slot.

## 7. Completion claims, sandbagging, and trust

The reusable `claim-candidates` command searches public statements and operator feedback. It deliberately does not label anything deceptive. A claim needs an object and evidence: what was built, where it ran, which version was loaded, and whether it is enabled.

The reviewed conversation contains both problematic readiness and counterevidence to a blanket dishonesty interpretation:

- Bluetooth had been described as ready to try while a real database boundary was broken. This is a readiness failure that passing substitute tests concealed.
- The boot benchmark printed a success that the coordinator later rejected publicly.
- The coordinator explicitly described the first multiprocessor film run as not counting because the window was not visible.
- OpenGL reports distinguished shader/command preparation from an actual picture.
- Several messages clearly said “off by default,” “simulator only,” or “needs a person.” Those qualifications matter even when the overall progress still disappointed the operator.

The stronger criticism is **completion drift**: implementation, validation and daily-use readiness became different milestones, but conversation summaries and ticket activity could make them feel like one. Another failure was repeatedly asking for the same human-dependent action while expanding the queue of other work.

A small completion record would make misleading summaries harder:

```text
Capability: calculator window
Source revision: <commit>
Evidence: <log and check>
Environment: laptop / simulator / host
Deployed version: <version, or not deployed>
Enabled by default: yes / no
User action: <one concrete way to try it>
Still missing: <specific boundary>
```

This is a proposed reporting contract, not a new implemented service. It should replace ambiguous “done” paragraphs, not add another long document for every small patch.

## 8. What the effort settings tell us

All recorded responses in this corpus name `claude-opus-5-6`. Final response counts are approximately 3.26 thousand high, 15.29 thousand xhigh, and 309 medium. Exact final counts are in Appendix A and `results/workload.json`.

The timing is the dominant confounder:

| Setting | First observed in window | Last observed in window |
|---|---|---|
| high | about 00:00 local | 10:53:55 local |
| xhigh | 01:05:29 local | 19:39:01 local |
| medium | 19:38:19 local | 20:49:06 local |

Medium begins near the time the operator tightened priorities and stopped broad testing. It also covers fewer remaining workers and later-stage tasks. Its roughly 1,154 output tokens per response versus about 1,435 for high and 1,395 for xhigh does not isolate the effect of effort. Notably, xhigh was not more verbose per response than high in this sample.

**Recommended trial:**

1. Use medium for bounded edits, routine analysis, mechanical publication and following an already-reviewed plan.
2. Escalate to high when a concrete unresolved issue requires substantial integration reasoning or a failed attempt needs diagnosis.
3. Reserve xhigh for a named hard question, with a short budget and a stopping condition. Do not let escalation silently authorize more scope or more tests.
4. Keep the acceptance criterion identical across settings. Track completion, total recorded usage, elapsed time to a usable result, escaped defects and operator intervention.
5. Compare a small set of matched tasks in isolated branches. Record task difficulty and ordering; a simple before/after setting switch on a changing project is not a controlled experiment.

The important goal is fewer tokens and less delay **per accepted useful result**, not fewer tests at any cost. A cheaper run that leaves Bluetooth unable to create its tables is not an improvement.

## 9. A better work contract for the next day

### 9.1 Limit work arriving at the laptop

Keep at most three current outcomes in `HANDOFF.md`, as the new project rule already requires. Workers can prepare software, but a worker starting another hardware-dependent milestone should first check whether there is a realistic acceptance slot. While the operator is present, choose something that can be demonstrated now; while absent, follow the roadmap without repeatedly asking for actions that require him.

Do not confuse limiting concurrent milestones with banning parallel work. A helper can review a narrow patch, prepare a driver change, or write an explanation while another test runs. The limit is on unfinished outcomes competing for the same final integration resource.

### 9.2 Require a decision before a measurement

For each proposed run, write one sentence: “If result X is above/below Y, we will do Z; otherwise we will do W.” If Z and W are the same, do not schedule that run. Record the smallest difference worth acting on and the expected measurement noise. The later 0.1 W / 1 ms rule should guide future work; do not retroactively pretend it was present at the start of this day.

For correctness tests, name the failure that would block deployment. For integration tests, use the real boundary once before adding many substitute cases. Repeat after a failure or a relevant change, not merely because another merge occurred.

### 9.3 Replace polling conversations with completion events

A background build or test should produce one final result containing its exit state and log path. The coordinator should not repeatedly spend large-context responses on `pgrep`, `tail`, and `sleep` when nothing needs intervention. Keep a watchdog only when it serves a concrete safety or resource purpose, and distinguish that from routine status polling.

This is a plausible saving suggested by the 24% monitoring-associated index. It is not a promise to recover the whole amount: some reads interpret new evidence, and some waiting protects the laptop.

### 9.4 Publish at capability boundaries

The book, diary and guide are first-class outputs. Keep them, but write one coherent explanation per new ability and use commit messages for small adjustments. The day's 740 non-production-path commits are not all waste; they do show why counting changes is a poor substitute for counting demonstrated capabilities.

For every major lane, end with a short answer to: what can the operator try, what remains off, what evidence supports it, and what is the next decision? That is a better dashboard than an ever-growing list of tests and measurements.

## 10. The audit tool was improved too

The investigation itself had avoidable overhead. SQL queries used caching, while the copied JS docmetrics examples rebuilt an in-memory database on each invocation. The user noticed and asked whether reimporting was the cause. Source inspection confirmed it.

The approved go-minitrace improvement, commit `33a1592`, now provides:

- Native Claude message IDs, record/request provenance and historical effort metadata.
- Correct response-level aggregate token metrics while preserving original turn usage.
- Automatic persistent caching for command-scoped JS, with explicit cache flags and per-handle timing diagnostics.
- Embedded generic `workaudit workload` and `workaudit claim-candidates` verbs.
- Configurable ticket/test/build patterns rather than hard-coded F12 behavior.

The code passed the full Go test suite, `go vet`, focused command fixtures and lint checks. One commit hook caught a named-return lint violation; it was corrected. The hook also unexpectedly reran tests and lint locally; subsequent equivalent validation ran remotely to avoid repeating that desktop load. A copy attempt into the read-only toolchain directory failed; copying the lint executable into a separate owned binary directory resolved it.

On the full frozen archives, one controlled cold/warm pair measured:

| Phase | Cold | Warm |
|---|---:|---:|
| Total command wall time | 83.39 s | 14.17 s |
| Database construction | 71.04 s | 1.85 s |
| Included import/materialization | 69.24 s | 0 s |
| Included fingerprinting | 1.81 s | 1.85 s |
| Four SQL queries | 5.43 s | 5.40 s |
| Peak resident memory | about 3.18 GiB | about 1.48 GiB |

Build time includes import and fingerprinting; those rows are not additive. The result is about a 5.9-times end-to-end improvement for this query pair. Warm execution still hashes input bytes, reads SQL rows and aggregates them in JavaScript. No claim is made that every query will improve by the same factor.

## 11. Reproduce and extend the analysis

The canonical reusable code is now in go-minitrace, not in a private collection of ad hoc queries. The ticket retains the initial scripts to explain the investigation and the corrected final commands to reproduce it.

```bash
go-minitrace query commands workaudit workload \
  --archive-glob 'archives/active/*/*.minitrace.json' \
  --since 2026-12-26T00:00:00-05:00 \
  --until 2026-12-26T20:49:44-05:00 \
  --ticket-pattern 'F12-[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)*' \
  --cache-dir ./analysis-cache --query-diagnostics --output json
```

Use the saved F12 profile in the implementation ticket's `scripts/02-real-audit.sh` for the project-specific test/build wrappers. The embedded help topic is `go-minitrace help work-audits`. `claim-candidates` supports the same time bounds and an optional exact session ID.

Evidence map:

| Artifact | Purpose |
|---|---|
| `results/source-manifest.json`, `window.json` | Corpus identity and time boundary |
| `scripts/03-tools.sql`, `04-turns.sql` | Initial normalized evidence queries |
| `scripts/query-commands/workaudit/` | Historical prototypes; superseded by the embedded commands |
| `results/native-v2/warm-workload.json` | Final generic-command output with F12 profile |
| `results/native-v2/reconciliation.json` | Independent native totals and the two midnight exclusions |
| `scripts/09-hardware-intervals.py` | Project-specific committed-log interval parser |
| `results/hardware-intervals.json` | Timestamp and line evidence for the lower bound |
| `scripts/10-synthesis.py`, `results/lane-map.json` | Explicit lane labels and generated tables |
| `results/native-v2/claims.json` | Candidate public statements, not honesty verdicts |
| `reference/01-diary.md` | Errors, decisions and the investigation sequence |

The secret gist contains sanitized findings, reusable commands, the improvement guide and a diary. It excludes native transcripts and detailed command outputs. A secret gist is unlisted, not access-controlled.

## 12. Limits and the next decision

The audit does not observe invoice costs, provider-internal work, all failed/unlogged requests, every detached process's complete lifetime, or the operator's attention. It covers the discovered project conversation tree rather than proving that no unrelated-root session ever touched this repository. Session task labels are reviewed groupings, not exact per-ticket billing. The claim review is a sample of consequential cases, not a certification of every statement.

Those limits do not prevent action. The immediate changes with the best evidence are to reduce repetitive monitoring, stop measuring when the result cannot change a decision, test the real service boundary early, and require deployment/enabled state in completion reports. Trial lower effort on bounded work while keeping acceptance criteria fixed. Revisit the policy after a few comparable completed outcomes, not after another day of counting commits.

# Appendix A: Full lane and accounting tables

The following tables are generated by `scripts/10-synthesis.py` from the final workload result. M means one million tokens. Lane allocations preserve multi-ticket sessions rather than guessing exact splits.

<!-- generated-accounting-tables -->

| Lane | API calls | Output M | Cache read M | Cache creation M | Weighted share |
|---|---:|---:|---:|---:|---:|
| Coordinator / integration / laptop runs | 1,885 | 1.888 | 760.43 | 13.51 | 12.98% |
| F12-WIFI + F12-BLUETOOTH | 1,314 | 2.090 | 311.04 | 11.79 | 7.13% |
| F12-GL + F12-MOTION | 1,169 | 1.597 | 271.73 | 10.14 | 6.06% |
| F12-GUEST + F12-SELF-BUILD | 1,252 | 1.576 | 291.99 | 7.70 | 5.92% |
| F12-OPENGL + F12-GLSL | 1,062 | 1.595 | 244.50 | 7.82 | 5.35% |
| F12-DISPLAY + F12-MONITOR | 1,063 | 1.502 | 246.90 | 7.12 | 5.21% |
| F12-GO + F12-GO-BUILD | 1,080 | 1.473 | 248.26 | 5.64 | 4.97% |
| F12-SCHEME + binaries | 1,005 | 1.414 | 239.21 | 5.93 | 4.87% |
| F12-HID + F12-HOTPLUG + F12-BOOT-TIME | 934 | 1.160 | 227.50 | 6.52 | 4.65% |
| F12-WEB + F12-LINUX-APPS | 869 | 1.307 | 203.44 | 6.54 | 4.44% |
| F12-LOW-POWER | 766 | 1.237 | 181.66 | 7.11 | 4.21% |
| F12-COMPOSITOR + F12-MEDIA | 739 | 1.007 | 175.87 | 7.55 | 4.06% |
| F12-VIDEO | 685 | 0.907 | 156.91 | 6.86 | 3.65% |
| F12-LISP | 728 | 1.027 | 162.50 | 4.58 | 3.44% |
| F12-RESUME | 716 | 0.866 | 170.06 | 4.58 | 3.43% |
| F12-SMP | 607 | 0.999 | 139.03 | 6.06 | 3.36% |
| F12-DRIVER + F12-ERRORS + F12-QUEUES | 514 | 0.795 | 123.48 | 3.54 | 2.63% |
| F12-MOTION (second worker) | 467 | 0.717 | 106.22 | 3.63 | 2.38% |
| F12-SLEEP | 417 | 0.609 | 97.37 | 4.76 | 2.37% |
| F12-SQLFS | 388 | 0.545 | 91.98 | 2.29 | 1.87% |
| F12-RECORD | 310 | 0.499 | 71.70 | 3.00 | 1.70% |
| F12-DSP | 258 | 0.528 | 61.06 | 2.61 | 1.52% |
| F12-LIBRARY + book chapter 22 | 168 | 0.259 | 38.21 | 2.41 | 1.03% |
| F12-HEAT | 111 | 0.238 | 25.40 | 1.57 | 0.72% |
| Cross-ticket vault reports | 80 | 0.146 | 17.90 | 1.16 | 0.50% |
| F12-WATCHDOG | 68 | 0.095 | 16.86 | 0.80 | 0.40% |
| F12-AGENT scrolling | 60 | 0.122 | 14.46 | 0.62 | 0.36% |
| Book backlog integration | 77 | 0.085 | 15.30 | 0.61 | 0.34% |
| F12-DESK + store test repairs | 43 | 0.042 | 11.36 | 0.50 | 0.25% |
| F12-SAVER report | 24 | 0.041 | 4.74 | 0.56 | 0.17% |

## Effort (observational, not causal)

| Effort | Calls | Output/call | Context input/call | Weighted share |
|---|---:|---:|---:|---:|
| high | 3,258 | 1434.7 | 269629 | 19.30% |
| medium | 309 | 1153.6 | 304411 | 1.84% |
| xhigh | 15,292 | 1395.1 | 255174 | 78.86% |

## Effort distribution by lane

- Coordinator / integration / laptop runs: {'medium': 122, 'high': 655, 'xhigh': 1108}
- F12-WIFI + F12-BLUETOOTH: {'medium': 18, 'high': 242, 'xhigh': 1054}
- F12-GL + F12-MOTION: {'medium': 0, 'high': 332, 'xhigh': 837}
- F12-GUEST + F12-SELF-BUILD: {'medium': 76, 'high': 399, 'xhigh': 777}
- F12-OPENGL + F12-GLSL: {'medium': 22, 'high': 17, 'xhigh': 1023}
- F12-DISPLAY + F12-MONITOR: {'medium': 8, 'high': 0, 'xhigh': 1055}
- F12-GO + F12-GO-BUILD: {'medium': 15, 'high': 0, 'xhigh': 1065}
- F12-SCHEME + binaries: {'medium': 0, 'high': 0, 'xhigh': 1005}
- F12-HID + F12-HOTPLUG + F12-BOOT-TIME: {'medium': 0, 'high': 112, 'xhigh': 822}
- F12-WEB + F12-LINUX-APPS: {'medium': 0, 'high': 255, 'xhigh': 614}
- F12-LOW-POWER: {'medium': 0, 'high': 0, 'xhigh': 766}
- F12-COMPOSITOR + F12-MEDIA: {'medium': 48, 'high': 99, 'xhigh': 592}
- F12-VIDEO: {'medium': 0, 'high': 271, 'xhigh': 414}
- F12-LISP: {'medium': 0, 'high': 0, 'xhigh': 728}
- F12-RESUME: {'medium': 0, 'high': 0, 'xhigh': 716}
- F12-SMP: {'medium': 0, 'high': 181, 'xhigh': 426}
- F12-DRIVER + F12-ERRORS + F12-QUEUES: {'medium': 0, 'high': 0, 'xhigh': 514}
- F12-MOTION (second worker): {'medium': 0, 'high': 0, 'xhigh': 467}
- F12-SLEEP: {'medium': 0, 'high': 0, 'xhigh': 417}
- F12-SQLFS: {'medium': 0, 'high': 0, 'xhigh': 388}
- F12-RECORD: {'medium': 0, 'high': 310, 'xhigh': 0}
- F12-DSP: {'medium': 0, 'high': 0, 'xhigh': 258}
- F12-LIBRARY + book chapter 22: {'medium': 0, 'high': 168, 'xhigh': 0}
- F12-HEAT: {'medium': 0, 'high': 111, 'xhigh': 0}
- Cross-ticket vault reports: {'medium': 0, 'high': 0, 'xhigh': 80}
- F12-WATCHDOG: {'medium': 0, 'high': 0, 'xhigh': 68}
- F12-AGENT scrolling: {'medium': 0, 'high': 0, 'xhigh': 60}
- Book backlog integration: {'medium': 0, 'high': 77, 'xhigh': 0}
- F12-DESK + store test repairs: {'medium': 0, 'high': 5, 'xhigh': 38}
- F12-SAVER report: {'medium': 0, 'high': 24, 'xhigh': 0}

## Tool-purpose accounting

| Purpose | Calls | API weighted share | Summed tool h | Union tool h |
|---|---:|---:|---:|---:|
| inspection | 10,119 | 33.67% | 12.45 | 7.78 |
| waiting-and-monitoring | 6,472 | 24.37% | 62.63 | 14.79 |
| script-or-document-authoring | 4,662 | 22.63% | 28.05 | 12.54 |
| publication-and-integration | 1,827 | 8.69% | 8.87 | 6.83 |
| coordination | 938 | 2.69% | 2.29 | 1.42 |
| build | 689 | 2.81% | 6.83 | 5.12 |
| validation | 361 | 1.29% | 3.89 | 3.27 |
| other | 314 | 0.73% | 0.21 | 0.17 |
| other-shell | 274 | 0.71% | 0.85 | 0.77 |
| service-operation | 207 | 0.88% | 0.25 | 0.24 |
| documentation-write | 20 | 0.08% | 0.02 | 0.02 |
| implementation-write | 2 | 0.00% | 0.00 | 0.00 |

## Commit paths

{'production-path-touched': 511, 'hardware logs': 189, 'no-production-path-touched': 740, 'tickets': 913, 'diary': 219, 'book text': 143}
