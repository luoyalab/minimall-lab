# 后端架构与接口设计

本文定义 MiniMall 后端的**分层、边界与面向接口**约定，与 [architecture.md](./architecture.md)（领域拆分）和 [layers.md](./layers.md)（四层部署）互补。

## 设计原则

| 原则 | 含义 | 落地 |
|------|------|------|
| **高内聚** | 同一业务能力在同一 bounded context 内闭环 | `internal/<domain>/` 单包负责一个库、一套迁移 |
| **低耦合** | 域间仅通过 gRPC / 事件 / 读模型契约通信 | 禁止 `internal/order` import `internal/product` |
| **面向接口** | 应用层依赖端口（interface），适配器在边缘 | `order/ports.go`、`order/client/grpc.go` |
| **传输与领域分离** | Protobuf 仅在 gRPC 边界出现 | 域内用 `ProductQuote` 等结构体，不用 `*pb.Product` |
| **网关薄、编排显式** | HTTP 只做鉴权、绑定、转发 | 跨域流程进 `internal/orchestration` 或归属主域 |

## 分层模型（单服务内）

```text
cmd/<service>/main.go          # 组装：kit.Run → Repository → Service → gRPC
        │
        ▼
transport   grpc_server.go     # pb ↔ domain 转换，无业务规则
        │
        ▼
application service.go         # 用例、状态机、编排下游 Port
        │
        ▼
domain      domain.go / ports.go   # 实体、值对象、出站端口 interface
        │
        ▼
persistence repository.go + repository_mysql.go
```

**依赖方向**：`transport → application → domain ← persistence`；`application` 通过 **Port** 调用其他服务，不 import 对方 `internal` 包。

### 服务入口（`cmd/*/main.go`）

每个服务的 `main.go` 仅负责**配置路径 + 委托给域内 `Run`**，组装逻辑下沉到 `internal/<domain>/run.go`：

```go
// cmd/user-service/main.go
func main() {
    kit.Run(userdb.AppOptions("configs/user-service.yml"), user.Run)
}
```

- `kit.Run`：Bootstrap、信号处理、`defer app.Close()`、统一错误日志
- `migrations/<db>.AppOptions`：仅嵌入本库 DDL；配置里只有 `mysql.dsn`
- `<domain>.Run(app *kit.App)`：Repository → Service → gRPC/HTTP/Consumer 组装
- `order/client.NewPorts`：一次性注入订单域全部出站 gRPC 适配器（组装在 `order/wire`，避免 `order` ↔ `client` 循环依赖）
- `events.Subscriber` / `events.StartOutboxIfEnabled`：事件订阅与 Outbox 启动

## 模块边界

### 核心业务域（各自 `*_db`）

| 包 | 职责 | 出站端口 |
|----|------|----------|
| `user` | 用户、认证、地址、购物车 | 无（被 order 调用） |
| `product` | 商品目录、SPU/SKU | 无 |
| `inventory` | 库存数量与扣减 | 无 |
| `order` | 下单编排、状态机、补偿 | `UserPort`, `ProductPort`, `InventoryPort`, `PaymentPort`, `FlashSalePort`, `CartPort` |
| `payment` | 支付与 Outbox | 无（事件通知 order） |
| `flashsale` | 秒杀活动与预约 | 无 |
| `analytics` | CQRS 查询、报表 | 无 |
| `rating` | 评价（读 `read_db`） | 无 |

### 横切与边缘

| 包 | 职责 |
|----|------|
| `kit` | 启动、MySQL/Redis/NATS、指标、Outbox 原语；`Run` / `MySQLOptions` 统一 `cmd` 入口 |
| `events` | 事件 subject/stream 契约；`StartOutboxIfEnabled` 封装 Outbox 启动 |
| `readmodel` | **读模型写入契约**（`CDCWriter`），供 CDC 与 analytics 解耦 |
| `orchestration` | **跨域工作流**（无 HTTP、无具体 gRPC 类型） |
| `gateway` | HTTP、JWT、限流；gRPC 适配器 `orchestration_adapters.go` |
| `cdc` | Binlog 同步，依赖 `readmodel.CDCWriter` 而非 `analytics` 包 |

## 端口与适配器（示例：订单）

```go
// internal/order/ports.go — 应用层定义的出站接口
type ProductPort interface {
    GetProduct(ctx context.Context, productID string) (ProductQuote, error)
}
type CartPort interface {
    ClearCart(ctx context.Context, userID string) error
}

// internal/order/client/grpc.go — 基础设施适配器
func (c Product) GetProduct(...) (order.ProductQuote, error) {
    p, err := c.products.GetProduct(ctx, &pb.GetProductRequest{...})
    return order.ProductQuote{ID: p.GetProductId(), Price: p.GetPrice(), ...}, err
}
```

下单成功后 **清空购物车** 由 `order-service` 通过 `CartPort` 完成，网关不再串联 `User.ClearCart`（避免订单已创建却因清车失败返回 502）。

## 跨域编排

| 场景 | 位置 | 说明 |
|------|------|------|
| 下单 | `order/service.go` | 同步 saga：用户→商品→库存→支付 |
| 支付成功 | `payment` Outbox + `order/consumer` | 异步事件 |
| 管理员一键发布 | `orchestration/publish_product.go` | 商品+库存+秒杀；网关 `handler_admin.go` 仅绑定 JSON |
| 读模型投影 | `analytics` 消费事件 + `cdc` binlog | 双通道；均写入 `read_db` |

编排包 **只定义** `CatalogPort`、`StockPort`、`FlashSalePort`；`gateway/orchestration_adapters.go` 用 gRPC client 实现。

## 禁止与允许

| ❌ 禁止 | ✅ 允许 |
|---------|---------|
| `internal/A` import `internal/B` 的业务包 | A 通过 gRPC / NATS 调 B |
| `cdc` import `analytics` | `cdc` import `readmodel`；`main` 注入 `analytics.NewMySQLRepository` |
| 网关内 100+ 行 saga | `orchestration.Run` + 薄 handler |
| 域服务方法参数用 `*pb.X` | `grpc_server` 做 pb ↔ domain 映射 |
| 跨服务直连 MySQL | 每服务仅连自己的 DSN |

## 测试策略

- **域服务**：mock `Repository` 与 **Port**（见 `order/service_test.go`）
- **编排**：mock Port（见 `orchestration/publish_product_test.go`）
- **网关**：mock `pb.*ServiceClient`（见 `gateway/mock_clients_test.go`）
- **契约**：`scripts/contract_check.py`（OpenAPI ↔ 路由）

## 演进路线

1. 将 `router.go` 剩余内联 handler 迁入 `handler_*.go`
2. `user` 子域拆包（`auth` / `cart` / `address`）或独立 cart-service
3. `analytics/service` 引入域查询 struct，pb 仅留在 `grpc_server`
4. 秒杀「当前活动」下沉 `flash-sale-service`，去掉网关 Redis 业务状态
5. 稳定 CDC 后移除网关 `listOrders` 对 order-service 的回退

## 相关文档

- [architecture.md](./architecture.md) — 微服务地图与库隔离
- [rpc-internal.md](./rpc-internal.md) — gRPC 契约
- [testing.md](./testing.md) — 测试分层
- [observability.md](./observability.md) — 可观测性
