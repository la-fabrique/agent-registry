#!/usr/bin/env bash
# Starts the development stack (registry, PostgreSQL, Keycloak) and runs the integration tests inside its network.
# Arguments go to go test, e.g. npm run stack:verify -- -run TestAResourceAdmin. The stack stays up: npm run stack:down
# stops it.
set -euo pipefail
cd "$(dirname "$0")/.."
compose=(docker compose -f compose.yml -f compose.dev.yml -f compose.test.yml)
"${compose[@]}" up -d --build --wait registry-api
"${compose[@]}" run --rm integration-tests go test -tags=integration -count=1 "$@" ./internal/integration/...
