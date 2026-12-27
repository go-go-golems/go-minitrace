---
Title: Cached evidence-backed workload and validation audits
Ticket: MINITRACE-WORK-AUDIT
Status: active
Topics:
    - analysis
    - performance
DocType: index
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://pkg/adapters/claudecode/convert.go
      Note: Native response identity and effort
    - Path: repo://pkg/minitracecmd/core/workaudit/workload.js
      Note: Validated generic workload command
    - Path: repo://pkg/minitracejs/db_builder.go
      Note: Cache policy and diagnostic timings
ExternalSources: []
Summary: ""
LastUpdated: 2026-12-26T21:15:24.605086968-05:00
WhatFor: ""
WhenToUse: ""
---

# Cached evidence-backed workload and validation audits

## Overview

Implemented in `33a1592`, validated, and used on the frozen F12 corpus.
All tasks are checked; the ticket remains open for operator review.

- [Implementation guide](design-doc/01-workload-audits-without-repeated-imports-or-invented-precision.md)
- [Detailed diary](reference/01-implementation-diary.md)
- [Sanitized six-file gist](https://gist.github.com/wesen/30c176997d8749ab1fcbfdf9f208ad22)
- reMarkable: `/ai/2026/12/26/MINITRACE-WORK-AUDIT/MINITRACE Work Audit Implemented Guide.pdf`
- CLI introduction: `go-minitrace help work-audits`.

One observed cold/warm pair took 83.39/14.17 seconds. All four native token
components reconcile exactly. Full tests, vet, focused fixtures and both
repository linters passed. Raw project transcripts and claim outputs are not
included in this ticket.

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

- design-doc/ - Design and implementation guide
- reference/ - Prompt packs, API contracts, context summaries
- playbooks/ - Command sequences and test procedures
- scripts/ - Temporary code and tooling
- various/ - Working notes and research
- archive/ - Deprecated or reference-only artifacts
