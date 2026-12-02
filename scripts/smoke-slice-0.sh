#!/usr/bin/env bash
set -euo pipefail
# Slice 0 smoke — extended by Tasks 2-6. Fails until skeletons land.
test -f pnpm-workspace.yaml && grep -q "apps/\*" pnpm-workspace.yaml
test -f packages/schemas/package.json
grep -q "SESSION_SECRET" infrastructure/.env.example
grep -q "CREATE EXTENSION IF NOT EXISTS citext" services/api/migrations/0001_init.sql
grep -q "CREATE TABLE users" services/api/migrations/0001_init.sql
curl -sf localhost:8080/healthz | grep -q '"status":"ok"'
curl -sf localhost:8000/healthz | grep -q '"status":"ok"'
curl -sf localhost:3000 | grep -qi "paper2lab"
