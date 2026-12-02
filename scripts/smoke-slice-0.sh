#!/usr/bin/env bash
set -euo pipefail
# Slice 0 smoke — extended by Tasks 2-6. Fails until skeletons land.
test -f pnpm-workspace.yaml && grep -q "apps/\*" pnpm-workspace.yaml
test -f packages/schemas/package.json
