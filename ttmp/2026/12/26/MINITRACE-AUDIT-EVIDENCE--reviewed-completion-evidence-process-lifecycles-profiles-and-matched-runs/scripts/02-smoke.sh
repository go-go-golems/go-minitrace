#!/bin/bash
set -euo pipefail
ROOT=$(git rev-parse --show-toplevel)
REMOTE=f12-build/minitrace-work-audit
rsync -a "$ROOT/pkg/doc/work-audits.md" "uu.local:$REMOTE/src/pkg/doc/"
ssh uu.local "cd ~/$REMOTE/src && \
  export PATH=\$HOME/$REMOTE/toolchain/bin:\$PATH \
  GOROOT=\$HOME/$REMOTE/toolchain \
  GOMODCACHE=\$HOME/$REMOTE/modcache \
  GOCACHE=\$HOME/$REMOTE/gocache GOTOOLCHAIN=local GOWORK=off; \
  go build -p 2 -o ../out/go-minitrace ./cmd/go-minitrace && \
  ../out/go-minitrace query commands workaudit review \
    --manifest testdata/workaudit/review.json --output json"
