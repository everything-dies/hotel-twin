#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
export GOWORK=off GOTOOLCHAIN=local

snapshot() {
    find app features flags service services store -type f -exec shasum -a 256 {} + | LC_ALL=C sort
}

go generate ./...
first=$(snapshot)
go generate ./...
second=$(snapshot)
diff -u <(printf '%s\n' "$first") <(printf '%s\n' "$second")
go build ./...
go vet ./...
go test -race -count=1 -p 1 ./...
