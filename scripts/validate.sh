#!/usr/bin/env bash
set -euo pipefail
project="${DEVELOPMENT_ROOT:-${RUNNER_TEMP:?Set DEVELOPMENT_ROOT or RUNNER_TEMP}/development}/go-document-docx"
run="$(date -u +%Y%m%d-%H%M%S)"
export TMPDIR="$project/tmp/validate-$run" GOTMPDIR="$project/tmp/validate-$run/go-build"
export TEMP="$TMPDIR" TMP="$TMPDIR" GOCACHE="$project/caches/go-build" GOMODCACHE="$project/caches/go-modules"
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=-mod=readonly CGO_ENABLED=0
output="$project/artifacts/runs/validate-$run"
mkdir -p "$TMPDIR" "$GOTMPDIR" "$GOCACHE" "$GOMODCACHE" "$output"
cd "$(dirname "$0")/.."
test "$(go env GOVERSION)" = go1.27.5
test -z "$(gofmt -l .)"
if [[ -n "${GO_STANDARDS_CLI:-}" || " $* " == *" --standards "* ]]; then
    : "${GO_STANDARDS_CLI:?Set GO_STANDARDS_CLI to the v0.3.0 Linux amd64 executable}"
    [[ "$GO_STANDARDS_CLI" == /* ]] || { echo "Absolute standards path required" >&2; exit 1; }
    [[ "$(sha256sum -- "$GO_STANDARDS_CLI" | cut -d' ' -f1)" == 129659cc42c5ae06d4247bc4a9271e97584b2b80ef0886819486df7aa2dad137 ]] || { echo 'Standards checksum mismatch' >&2; exit 1; }
    registry="$(dirname -- "$GO_STANDARDS_CLI")/registry.json"
    [[ "$(sha256sum < "$registry" | cut -d' ' -f1)" == 1514e07f29539d6af41946c9e0a73712cbf82e28833164d99ad65d28ea7c8a4e ]] || { echo 'Registry checksum mismatch' >&2; exit 2; }
    for pkg in github.com/marcuoli/go-document-docx/document github.com/marcuoli/go-atomicfile/atomicfile; do
        "$GO_STANDARDS_CLI" -registry "$registry" -owner "$pkg" >/dev/null || { echo "Ownership check failed for $pkg" >&2; exit 2; }
    done
    "$GO_STANDARDS_CLI" -root . -policy .go-standards.json
fi
go test -count=1 ./...
go vet ./...
go mod verify
go build ./...
scan=false
for arg in "$@"; do
 case "$arg" in
 --race) CGO_ENABLED=1 go test -race -count=1 ./... ;;
 --standards) ;;
 --scan) scan=true ;;
 *) printf 'Unknown option: %s\n' "$arg" >&2; exit 2 ;;
 esac
done
go list -deps ./examples/report > "$output/legacy-dependencies.txt"
if grep -Eq 'docxgo|beevik/etree|golang.org/x/net/html|go-document-docx/editing|go-filesystems/cfb' "$output/legacy-dependencies.txt"; then
 printf 'Extended authoring entered legacy imports\n' >&2
 exit 1
fi
for example in report authoring text-attachment; do
 binary="$output/$example-example"
 go build -trimpath -buildvcs=false -o "$binary" "./examples/$example"
 go version -m "$binary" > "$output/$example-build-metadata.txt"
 if "$scan"; then go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 -mode=binary "$binary"; fi
done
go env -json GOVERSION GOOS GOARCH CGO_ENABLED GOWORK GOFLAGS > "$output/build-settings.json"
go list -m -json all > "$output/modules.json"
if "$scan"; then go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...; fi
printf 'Validated native examples and source. Evidence: %s\n' "$output"
