# Development

## Prerequisites

- Go version from `go.mod`
- Docker and Docker Compose
- `protoc`
- `protoc-gen-go`
- `protoc-gen-go-grpc`

## Common Commands

```bash
go run github.com/magefile/mage proto
go run github.com/magefile/mage test
go run github.com/magefile/mage build
go run github.com/magefile/mage up
```

## Regenerate Protobuf

```bash
go run github.com/magefile/mage proto
```

Generated code is committed so consumers do not need protoc for normal builds.

## Smoke Test

```bash
sh scripts/smoke.sh
```

Then pay the returned order:

```bash
curl -X POST http://localhost:18000/payments/{orderID}/pay
curl http://localhost:18000/admin/overview
```
