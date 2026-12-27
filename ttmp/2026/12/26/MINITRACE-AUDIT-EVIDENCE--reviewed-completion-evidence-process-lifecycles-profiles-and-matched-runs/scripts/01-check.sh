#!/bin/bash
set -euo pipefail
ROOT=$(git rev-parse --show-toplevel)
REMOTE=f12-build/minitrace-work-audit
rsync -a --delete --exclude=.git --exclude=ttmp --exclude=node_modules \
  --exclude=dist --exclude=web --exclude=.cache \
  "$ROOT/" "uu.local:$REMOTE/src/"
case ${1:-core} in
  core) CHECK='go test -p 2 ./pkg/workaudit' ;;
  final) CHECK='go test -p 2 ./pkg/workaudit ./pkg/minitracejs/... ./pkg/minitracecmd ./cmd/go-minitrace/cmds/query && go vet -p 2 ./pkg/workaudit ./pkg/minitracejs/... ./cmd/go-minitrace/cmds/query && golangci-lint run && go vet -p 2 -vettool=$HOME/f12-build/minitrace-work-audit/bin/glazed-lint -glazedclilint.allow-paths=pkg/analysis/,pkg/cli/,pkg/cmds/fields/,pkg/cmds/logging/,pkg/cmds/sources/,pkg/help/ ./cmd/... ./pkg/... && go build -p 2 -o ../out/go-minitrace ./cmd/go-minitrace && ../out/go-minitrace help --all >/dev/null' ;;
  *) echo 'Expected core or final' >&2; exit 2 ;;
esac
ssh uu.local "cd ~/$REMOTE/src && \
  export PATH=\$HOME/$REMOTE/bin:\$HOME/$REMOTE/toolchain/bin:\$PATH \
  GOROOT=\$HOME/$REMOTE/toolchain \
  GOMODCACHE=\$HOME/$REMOTE/modcache \
  GOCACHE=\$HOME/$REMOTE/gocache GOTOOLCHAIN=local GOWORK=off; \
  $CHECK"
