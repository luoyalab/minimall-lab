# Contributing

MiniMall Lab is structured like a small production service suite. Please keep changes aligned with these rules:

- Service entrypoints stay in `cmd/<service>`.
- Business rules belong in `internal/<domain>/service.go`.
- Persistence belongs behind repository interfaces.
- Service-to-service APIs must be declared in `proto/minimall.proto`.
- Generated protobuf code lives in `internal/pb`.
- DDL changes must be added under the owning service database in `migrations/<db>`.
- Migration files must include both `-- +goose Up` and `-- +goose Down`.
- New cross-cutting behavior belongs in `internal/kit`.
- Every significant behavior change needs focused tests.

Before opening a PR:

```bash
go run github.com/magefile/mage proto
go run github.com/magefile/mage test
go run github.com/magefile/mage build
docker compose config
```
