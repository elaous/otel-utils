#!/usr/bin/env bash
# Runs every port's tests, then compares the ports on random inputs.
set -euo pipefail
cd "$(dirname "$0")/.."
test -z "$(gofmt -l .)"
go vet ./...
go test ./...
(cd ts && node --test test.mjs)
(cd python && python3 -m unittest -q tests.test_cases)
python3 scripts/compare.py "${1:-1}"
