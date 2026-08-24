# orbitrelay

Satellite ground-station pass planning service. The service layer validates resources, detects overlapping windows, persists lifecycle events in JSONL, and replays them after restart. Plans progress draft -> planned -> ready -> executing -> completed; failures are represented explicitly.

Run with `go run ./cmd/orbitrelay -data ./data`; use `go run ./cmd/orbitrelay serve` for HTTP on `:8080`. Health: `curl http://localhost:8080/health`; create a plan: `curl -X POST 'http://localhost:8080/plans/p1?request_id=r1'`; query events: `curl http://localhost:8080/events?aggregate=p1`. Smoke: `powershell -File scripts/smoke.ps1`.
