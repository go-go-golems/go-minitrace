---
Title: Reviewed completion evidence, process lifecycles, profiles and matched runs
Ticket: MINITRACE-AUDIT-EVIDENCE
Status: active
Topics:
    - analysis
    - performance
DocType: index
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://cmd/go-minitrace/cmds/query/workaudit_review_test.go
      Note: Integrated regression evidence
    - Path: repo://pkg/minitracecmd/core/workaudit/review.js
      Note: Embedded command and archive resolution
    - Path: repo://pkg/minitracejs/workaudit.go
      Note: Fluent API and bounded manifest loading
    - Path: repo://pkg/workaudit/audit.go
      Note: Pure validation and analysis entry point
ExternalSources: []
Summary: ""
LastUpdated: 2026-12-26T22:37:30.955636065-05:00
WhatFor: ""
WhenToUse: ""
---

# Reviewed completion evidence, process lifecycles, profiles and matched runs

## Overview

Second-round review tooling: [PR #38](https://github.com/go-go-golems/go-minitrace/pull/38), stacked on PR #37. All requested tasks are complete; the ticket remains open for review. The pure core (`188d96f`) and
runtime/CLI integration (`31673b6`) implement reviewed claim links, explicit
process observations, versioned profiles and matched-run comparisons.

- [Intern guide](design-doc/01-from-workload-counts-to-reviewable-evidence-and-matched-comparisons.md)
- [Detailed diary](reference/01-implementation-diary.md)
- [Integration gate receipt](reference/07-corrected-integration-checks.txt)
- [Shipped CLI fixture output](reference/08-cli-smoke.json)

The initial guide was uploaded before code changes. The implemented edition
is delivered under `/ai/2026/12/26/MINITRACE-AUDIT-EVIDENCE/`.
The prior project retrospective was committed and pushed to the public vault
as `2c8e145` before this round began. No raw private transcripts are included.

This is explicit reviewed-input analysis, not automatic native process
reconstruction, external verification or causal model scoring. All affected
package tests, vet, both linters and CLI/help smoke passed remotely.

## Key Links

- **Related Files**: See frontmatter RelatedFiles field
- **External Sources**: See frontmatter ExternalSources field

## Status

Current status: **active**

## Topics

- analysis
- performance

## Tasks

See [tasks.md](./tasks.md) for the current task list.

## Changelog

See [changelog.md](./changelog.md) for recent changes and decisions.

## Structure

- design-doc/ - Design and implemented handoff
- reference/ - Prompt packs, API contracts, context summaries
- playbooks/ - Command sequences and test procedures
- scripts/ - Temporary code and tooling
- various/ - Working notes and research
- archive/ - Deprecated or reference-only artifacts
