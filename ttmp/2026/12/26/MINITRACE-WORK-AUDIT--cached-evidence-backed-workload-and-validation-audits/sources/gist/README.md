# Cached workload audits with go-minitrace

Validated implementation: commit `33a1592` in go-go-golems/go-minitrace.

## Contents

- `GUIDE.md`: technical design and implementation handoff.
- `workload.js`: validated generic embedded workload command.
- `claim-candidates.js`: candidate finder for human review, not a deception detector.
- `FINDINGS.md`: detailed operating-system project audit, including all task lanes.
- `DIARY.md`: sanitized investigation and implementation history.

These replace the preliminary prototype scripts previously published here.
The scripts use native Claude identity/effort metadata; reconvert old archives
with the updated binary before using them. The canonical copies are embedded
in `pkg/minitracecmd/core/workaudit/`.

## Results

The observed partial local day contains 18,859 provider responses and
26,364,579 output tokens. Native response IDs prevent cumulative transcript
records from being counted repeatedly. The initial 18,861 count included two
responses that began just before midnight; final membership uses the first
response record.

Committed laptop logs establish a lower bound of 6.86 hours of validation
occupancy. Monitoring-associated usage is substantial, but keyword categories
cannot establish how much testing was useless. Real capabilities shipped;
other integrations were incomplete or had inadequate substitute tests.
Recorded effort settings are confounded by task and time, so this day does
not establish that a higher effort setting caused overtesting or deception.

On the frozen corpus, a controlled cold/warm query pair took 83.39 seconds and
14.17 seconds. Warm materialization time was zero. This is one measured pair,
not a universal performance guarantee. Full Go tests, vet, focused fixtures
and repository linters passed.

No native transcripts, credentials, private notes or raw command-result dumps
are included. Repository-relative evidence references in the report refer to
the private project and are not bundled here. A secret gist is unlisted, not
access-controlled. Cloud document delivery does not prove device sync.
