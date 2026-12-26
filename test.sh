#!/bin/bash
# Runs every test, then go vet. A test that needs Typst or Pandoc fails when it is missing.
# It takes about 3 minutes on a 2-core Intel MacBook Air (macOS).
cd "$(dirname "$0")" || exit 1
export PATH="$HOME/.local/bin:$PATH" SMITTEN_REQUIRE_TOOLS=1
go test -count=1 ./...
tests=$?
go vet ./... && exit $tests
