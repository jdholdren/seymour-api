# Seymour worker loop: no-op job

*2026-12-07T04:31:05Z by Showboat dev*
<!-- showboat-id: 9f525a50-d4f9-4841-8471-a25127143b41 -->

The worker service leases supported work types from MySQL. The noop handler ignores payload input, returns success, and the worker records completion. The captured checks below show the implementation tests and a real locally enqueued job.

```bash
go test ./cmd/worker ./internal/worker >/dev/null && echo "targeted Go tests passed"
```

```output
targeted Go tests passed
```

```bash
docker compose exec -T mysql mysql -useymour -pseymour seymour -e "SELECT type, \`key\`, completed_at IS NOT NULL AS completed, fencing_generation FROM work_items WHERE id = '1E96374A-2185-409F-9A94-5631C28CCE25-noop';" 2>/dev/null
```

```output
type	key	completed	fencing_generation
noop	agent-verification-1E96374A-2185-409F-9A94-5631C28CCE25-noop	1	1
```
