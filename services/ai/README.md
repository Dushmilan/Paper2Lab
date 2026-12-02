# services/ai — Python AI skeleton (Slice 0)

FastAPI + Redis-worker stub. One route, no model code yet
(models, ingestion, and workers land in Slices 2–4):

- `GET /healthz` → `200 {"status":"ok"}`
- `python -m worker` → logs `no jobs in slice 0`, exits 0

```bash
pip install -r requirements.txt
pytest -v
```
