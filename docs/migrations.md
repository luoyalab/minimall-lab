# 数据库迁移

MiniMall 使用 [pressly/goose](https://github.com/pressly/goose) 管理 DDL 版本。

每个 RPC 服务**恰好**拥有一个逻辑库与一个迁移目录：

| 服务 | 数据库 | 迁移目录 |
| --- | --- | --- |
| `user-service` | `user_db` | `migrations/user_db` |
| `product-service` | `product_db`（categories, brands, spus, skus + 遗留 products） | `migrations/product_db` |
| `inventory-service` | `inventory_db` | `migrations/inventory_db` |
| `order-service` | `order_db` | `migrations/order_db` |
| `payment-service` | `payment_db` | `migrations/payment_db` |
| `analytics-service` | `read_db`（CQRS 读模型 + 日聚合） | `migrations/read_db` |

## 规则

- 禁止在 Navicat 或 shell 中手工改表。
- 禁止某服务迁移其他服务的数据库。
- 禁止跨库外键。
- 禁止跨服务 SQL 联表查询。
- 每条 DDL 变更必须与需要它的业务代码一同提交。
- 每个迁移文件必须同时包含 `-- +goose Up` 与 `-- +goose Down`。
- **不要**在 `internal/kit/mysql.go` 中维护重复 schema；`migrations/` 为唯一 DDL 来源。

## 运行时迁移

每个逻辑库在 `migrations/<db>/` 下**单独 embed**，只打进对应服务的二进制：

```go
// migrations/order_db/embed.go
//go:embed *.sql
var FS embed.FS
```

服务入口只引用自己的迁移包与单一 DSN：

```go
kit.Run(orderdb.AppOptions("configs/order-service.yml"), orderwire.Run)
```

```yaml
# configs/order-service.yml
mysql:
  dsn: "root:...@tcp(mysql:3306)/order_db?parseTime=true"
```

Goose 会在服务自有库中创建 `goose_db_version`。迁移失败则服务拒绝启动。

## 本地回滚

本地可使用 goose 命令回滚：

```bash
go run github.com/pressly/goose/v3/cmd/goose \
  -dir migrations/order_db \
  mysql "$ORDER_DSN" down
```

生产环境回滚须与应用版本回滚一并规划，尤其注意具有破坏性的 `Down` 步骤。
