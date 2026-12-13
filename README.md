# todo-api

A small todo HTTP API, built by Nexus Builder as a first end-to-end trial.

The starting point is only a health check. Features arrive as Builder pull requests.

```bash
go test ./...
go run .   # listens on :8080 (PORT overrides)
curl localhost:8080/health
```

CI (`.github/workflows/ci.yml`) runs one job, `Go Gate`: gofmt, vet, race tests, build.
That check name is the one Builder waits on before it merges.
