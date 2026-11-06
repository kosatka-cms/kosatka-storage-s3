#!/usr/bin/env bash
# The integration tests on an S3-compatible storage (go test -tags
# integration): starts it from docker-compose.test.yml, runs the tests,
# stops it. Docker needed.
set -euo pipefail
cd "$(dirname "$0")/.."

compose="docker compose -f docker-compose.test.yml -p kosatka-storage-s3-test"
trap '$compose down -v >/dev/null 2>&1' EXIT
$compose up -d --wait

export KOSATKA_TEST_S3="http://test:test-secret@127.0.0.1:39000/kosatka-test"
go test -tags integration -count=1 "$@" ./...
