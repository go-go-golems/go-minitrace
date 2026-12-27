#!/bin/bash
# Run on the build host from ~/f12-build/day-audit.
set -euo pipefail
BIN=$HOME/f12-build/minitrace-work-audit/out/go-minitrace
mkdir -p results/native-v2
if [[ ${RECONVERT:-1} == 1 ]]; then
  "$BIN" convert claude-code --source-list sources.txt --no-subagents \
    --output-dir archives-native-v2 > results/native-v2/conversion.txt
fi
ARGS=(query commands workaudit workload
  --archive-glob 'archives-native-v2/active/*/*.minitrace.json'
  --since 2026-12-26T00:00:00-05:00
  --until 2026-12-26T20:49:44-05:00
  --ticket-pattern 'F12-[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)*'
  --validation-pattern '\bpython3?\s+(?:-\w+\s+)*(?:\S*/)?(?:benchtest|check|[\w-]*(?:test|check)[\w-]*)\.py\b|tools/far\.sh sim\b|\bnode\s+(?:\S*/)?browse\.mjs\b'
  --build-pattern 'tools/far\.sh build'
  --cache-dir ./cache-native-v2 --query-diagnostics --output json)
for phase in ${PHASES:-cold warm}; do
  /usr/bin/time -f 'elapsed_s=%e max_rss_kib=%M' \
    -o "results/native-v2/$phase-time.txt" \
    "$BIN" "${ARGS[@]}" > "results/native-v2/$phase-workload.json" \
    2> "results/native-v2/$phase-diagnostics.txt"
done
"$BIN" query commands workaudit claim-candidates \
  --archive-glob 'archives-native-v2/active/*/*.minitrace.json' \
  --since 2026-12-26T00:00:00-05:00 --until 2026-12-26T20:49:44-05:00 \
  --cache-dir ./cache-native-v2 --query-diagnostics --output json \
  > results/native-v2/claims.json 2> results/native-v2/claims-diagnostics.txt
"$BIN" help --all > results/native-v2/help-all.txt
"$BIN" help work-audits > results/native-v2/help-work-audits.txt
sha256sum "$BIN" > results/native-v2/binary-sha256.txt
