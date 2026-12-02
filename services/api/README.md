# services/api — Go API skeleton (Slice 0)

`chi` + `pgx`. Two routes, no auth yet (auth lands in Slice 1):

- `GET /healthz` → `200 {"status":"ok"}` (no DB touch)
- `GET /readyz` → `200 {"status":"ready","db":true}` when `DATABASE_URL`
  pings, else `503 {"status":"not_ready","db":false}`

Refuses to boot when `SESSION_SECRET` starts with `CHANGEME`.

```bash
go test ./...
go build ./...
```
