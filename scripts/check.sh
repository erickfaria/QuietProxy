#!/bin/sh
# Local checks only. No tags, uploads or running containers.
set -eu
cd "$(dirname "$0")/.."
unformatted=$(gofmt -l cmd)
if [ -n "$unformatted" ]; then
    printf 'Run gofmt on:\n%s\n' "$unformatted" >&2
    exit 1
fi
go vet ./...
go test -race -count=1 ./...
tmp=$(mktemp -d)
trap 'rm -f "$tmp/amd64" "$tmp/arm64"; rmdir "$tmp"' EXIT
for arch in amd64 arm64; do
    CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -o "$tmp/$arch" ./cmd/quietproxy
    echo "Built linux/$arch"
done
ADMIN_PASSWORD=validation-placeholder-only docker compose config --quiet
echo "Compose configuration OK"
