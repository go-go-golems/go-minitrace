#!/bin/bash
# Remote compiler/cache paths stay inside the approved f12-build workspace.
set -euo pipefail
ROOT=$(git rev-parse --show-toplevel)
REMOTE=f12-build/minitrace-work-audit
rsync -a --delete --exclude=.git --exclude=ttmp --exclude=node_modules \
  --exclude=dist --exclude=web --exclude=.cache \
  "$ROOT/" "uu.local:$REMOTE/src/"
ssh uu.local "cd ~/$REMOTE/src && \
  export PATH=\$HOME/$REMOTE/toolchain/bin:\$PATH \
  GOROOT=\$HOME/$REMOTE/toolchain \
  GOMODCACHE=\$HOME/$REMOTE/modcache \
  GOCACHE=\$HOME/$REMOTE/gocache GOTOOLCHAIN=local GOWORK=off; \
  go test -p 2 ./pkg/adapters/claudecode ./pkg/minitracedb \
    ./pkg/minitracejs/... ./pkg/minitracecmd \
    ./cmd/go-minitrace/cmds/query && \
  go build -p 2 -o ../out/go-minitrace ./cmd/go-minitrace"
