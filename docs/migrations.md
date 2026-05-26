# Database Migrations

MiniMall Lab uses `pressly/goose` for DDL version management.

Each RPC service owns exactly one logical database and exactly one migration directory:

| Service | Database | Migration directory |
| --- | --- | --- |
| `user-service` | `user_db` | `migrations/user_db` |
| `product-service` | `product_db` | `migrations/product_db` |
| `inventory-service` | `inventory_db` | `migrations/inventory_db` |
| `order-service` | `order_db` | `migrations/order_db` |
| `payment-service` | `payment_db` | `migrations/payment_db` |
| `analytics-service` | `read_db` | `migrations/read_db` |

## Rules

- Do not edit a database manually in Navicat or a shell.
- Do not let one service migrate another service's database.
- Do not add cross-database foreign keys.
- Do not rely on cross-service SQL joins.
- Every DDL change must be committed with the business code that requires it.
- Every migration file must include both `-- +goose Up` and `-- +goose Down`.

## Runtime Migration

Migrations are embedded into service binaries via:

```go
//go:embed */*.sql
var FS embed.FS
```

During bootstrap, each service calls goose only for its own directory:

```go
kit.Bootstrap(kit.AppOptions{
    DSN:           func(c kit.MySQLConfig) string { return c.OrderDSN },
    MigrationFS:   migrations.FS,
    MigrationPath: "order_db",
})
```

Goose creates `goose_db_version` in the service-owned database. If a migration fails, the service refuses to start.

## Manual Rollback

For local rollback, use goose directly:

```bash
go run github.com/pressly/goose/v3/cmd/goose \
  -dir migrations/order_db \
  mysql "$ORDER_DSN" down
```

Production rollback should be paired with application version rollback and reviewed carefully, especially for destructive `Down` steps.
