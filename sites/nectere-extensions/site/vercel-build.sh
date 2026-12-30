#!/bin/sh
set -eu
SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
REPO_DIR="$(CDPATH= cd -- "$SCRIPT_DIR/.." && pwd)"
export PATH="$PATH:/usr/local/go/bin"
cd "$REPO_DIR"
export GOWORK=off GOTOOLCHAIN=auto
exec go run -mod=readonly ./cmd/nectere-extensions-site
