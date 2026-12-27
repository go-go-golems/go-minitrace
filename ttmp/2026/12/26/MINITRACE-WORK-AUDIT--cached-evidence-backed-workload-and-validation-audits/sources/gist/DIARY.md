# Investigation and implementation diary

## 1. Define the observation window and recover identities

The task was to audit a local day's OS-development activity: usage by task,
testing versus useful delivery, monitoring overhead, and recorded effort.
Thirty active sources were frozen. Session start dates were not used as a
proxy for activity dates. Native response IDs showed that multiple transcript
records represented the same cumulative provider response. Naive row sums
inflated output usage by about 2.65 times.

The final policy assigns each full response to its first observed record.
Two responses began just before midnight, explaining the correction from
18,861 preliminary responses to 18,859 final responses. All four final usage
components reconcile with an independent native-source calculation.

## 2. Separate evidence from classifications

A first classifier mislabeled a process-status command containing a test-runner
name as a new test. Inspection is now considered before runner matching.
A claim query timed out because it repeatedly joined large session metadata;
child identifiers are fetched once instead. A remote shell lacked Node in its
PATH; the existing executable was used explicitly.

Committed laptop log start/exit pairs establish 6.8603 hours of validation
occupancy. This is a lower bound, including setup, not CPU time or the complete
lifetime of every detached process. Tool-worker sums and interval unions are
separate measures and cannot be added to the laptop occupancy number.

Reviewed outcomes included real runtime services and application windows,
an OpenGL rendering failure, and a Bluetooth database boundary that a permissive
substitute failed to test. These establish concrete readiness problems, not
intentional dishonesty. Effort comparisons remain confounded by task and time.

## 3. Fix the audit tool rather than repeatedly importing

The operator asked whether imports were repeated. They were: the SQL path used
caching, while JS builders defaulted to memory. After scope confirmation, the
implementation preserved the standalone default while making command runtimes
use automatic persistent caching.

Native Claude identity and effort metadata, corrected aggregate usage, cache
version invalidation, per-handle timing diagnostics and two generic embedded
commands were added. Project-specific runner and ticket patterns are supplied
as options, not hard-coded. Relational queries contribute to query timings.

## 4. Validate and correct

The full Go test suite and vet passed remotely. Focused fixtures cover identity,
caching, interval clipping, blocked calls, polling and child-session claims.
A commit hook caught a named-return lint violation; explicit construction and
return assembly fixed it. The hook also unnecessarily reran checks on the desk
machine. Equivalent subsequent tests and both linters ran remotely; the final
commit suppressed duplicate hooks without changing their configuration.

A tool copy into a read-only toolchain directory failed with permission denied;
a separate writable executable directory resolved it. No toolchain permissions
were changed.

One cold/warm full-corpus pair took 83.39/14.17 seconds. Warm import time was
zero. Fingerprinting still took about 1.8 seconds, and four queries about
5.4 seconds. The final lint-corrected binary reproduced all audit data; only
its timing diagnostics differed. Implementation commit: `33a1592`.

## 5. Deliver without overstating

The technical guide was uploaded before implementation. The final audit and
updated implementation guide accompany validated generic commands here.
This gist originally held prototypes; those have now been replaced.
Raw sources and detailed command outputs remain private.

Recommended next decisions: reduce redundant polling, require a decision and
stop condition before measurement, test real integration boundaries early,
and run a bounded lower-effort trial with identical acceptance criteria.
No additional model experiment or hardware work was started by this audit.
