# MiniMall 学习指南

本文档面向**第一次接触本仓库**的开发者，提供从「能跑起来」到「能改代码、能排障」的渐进式学习路径。项目已有较完整的架构/API/测试文档，本指南侧重**怎么学、先读什么、练什么**。

---

## 1. 你将学到什么

MiniMall 是一个受 [OpenIM](https://github.com/openimsdk/open-im-server) 风格启发的**电商微服务实验场**。它刻意保持业务面精简，却把生产级基础设施做完整：

| 主题 | 项目中的体现 |
|------|-------------|
| 微服务拆分 | 11 个 Go 服务，每域独立 MySQL 逻辑库 |
| 契约驱动 | 独立 `protocol/` 模块，protobuf + gRPC |
| 服务发现 | etcd 租约注册，网关 RPC 连接池 |
| 同步编排 | 下单 Saga：用户 → 商品 → 库存 → 支付 |
| 异步解耦 | 事务性 Outbox + NATS 领域事件 |
| CQRS | 事件投影 + Binlog CDC 双通道读模型 |
| 高并发秒杀 | Redis + Lua 原子扣减，独立 `flash_sale_db` |
| 可观测性 | Prometheus / Jaeger / Loki + Grafana |
| 工程化 | Mage、Goose 迁移、CI、契约测试、全量 API 测试 |

学完本指南，你应能：

1. 本地启动全栈并完成一次「注册 → 下单 → 支付 → 看报表」闭环；
2. 说清一次 HTTP 请求如何穿过网关到达 gRPC 服务；
3. 解释订单状态如何从 `STOCK_LOCKED` 变为 `PAID`；
4. 知道改 API、改 RPC、改表结构分别动哪些目录；
5. 用日志、链路、指标定位常见故障。

---

## 2. 三十分钟上手

### 2.1 启动环境

```bash
# 首次或改 Go 代码后
go run github.com/magefile/mage rebuild
go run github.com/magefile/mage up
```

| 入口 | 地址 | 说明 |
|------|------|------|
| API 网关 | http://localhost:18000 | 所有 HTTP 接口 |
| 前端（可选） | http://localhost:5173 | `cd frontend && npm run dev` |
| Grafana | http://localhost:3000 | admin / minimall |
| Jaeger | http://localhost:16686 | 分布式链路 |
| Prometheus | http://localhost:29090 | 指标 |

### 2.2 跑通最小闭环

```bash
# 1. 健康检查
curl -s http://localhost:18000/healthz

# 2. 冒烟测试（注册、发布商品、下单、支付）
sh scripts/smoke.sh

# 3. 全量 API 测试（56 个接口）
python3 scripts/api_full_test.py

# 4. 单元测试 + 契约检查
sh scripts/test_unit.sh
```

### 2.3 前端联调最短路径

1. 管理员登录：`/admin-login`（admin / minimall-admin）
2. 后台一键发布：`/admin/publish`（商品 + 库存 + 可选秒杀）
3. 用户注册/登录：`/login`
4. 普通购买：首页 → 购物车 → 提交订单 → 支付
5. 秒杀：首页「限时秒杀」→ 抢购 → 下单

业务 API 分阶段说明见 [minimal-mall-api.md](./minimal-mall-api.md)。

---

## 3. 概念地图（先建立全局观）

```text
                         ┌─────────────────────────────────────┐
                         │           Client / Frontend          │
                         └──────────────────┬──────────────────┘
                                            │ HTTP
                         ┌──────────────────▼──────────────────┐
                         │  api-gateway (Gin)                   │
                         │  JWT · 限流 · 路由 · 链路头传播       │
                         └──────────────────┬──────────────────┘
                                            │ gRPC (etcd 发现)
        ┌───────────────┬───────────┬───────┴───────┬───────────┬──────────────┐
        ▼               ▼           ▼               ▼           ▼              ▼
   user-service   product-service  inventory   order-service  payment   flash-sale
        │               │           │               │           │              │
        ▼               ▼           ▼               ▼           ▼              ▼
     user_db       product_db   inventory_db    order_db    payment_db   flash_sale_db
                                            │           │
                                            │ Outbox    │ Outbox
                                            └─────┬─────┘
                                                  ▼
                                            NATS order.events
                                    ┌─────────────┼─────────────┐
                                    ▼             ▼             ▼
                          analytics-service  notification   (未来更多消费者)
                                    │
                                    ▼
                                 read_db  ◄── cdc-sync-service (binlog)
```

### 3.1 三大铁律（务必记住）

详见 [architecture.md](./architecture.md)：

1. **Database-per-service**：禁止跨服务直连对方 MySQL。
2. **单向依赖**：例如 `product-service` 不调用 `order-service`；编排集中在 `order-service` 或 `orchestration`。
3. **异步解耦**：支付成功后的读模型更新、通知等走 **Outbox + NATS**，不在支付 RPC 里串行改订单。

### 3.2 单服务内分层

详见 [backend-architecture.md](./backend-architecture.md)：

```text
cmd/*/main.go          → 仅配置路径 + kit.Run + domain.Run
transport (grpc_server) → pb ↔ 领域 struct，不写业务规则
application (service)   → 用例、状态机、调用 Port
domain (ports)          → 出站接口 interface
persistence (repository) → MySQL / Redis
```

**依赖方向**：`transport → application → domain ← persistence`；跨域只通过 **gRPC / 事件 / 读模型**。

---

## 4. 分阶段学习路径

按顺序推进；每阶段都有「读代码 → 动手 → 验证」三步。

### 阶段 0：仓库结构与工具链（约 1 小时）

**读：**

- [README.md](../README.md) — 服务一览、Mage 命令
- [development.md](./development.md) — 环境、构建、测试
- [migrations.md](./migrations.md) — 各库归属与 Goose 迁移

**目录速记：**

| 路径 | 含义 |
|------|------|
| `cmd/*-service/` | 进程入口，通常 5～10 行 |
| `internal/<domain>/` | 领域逻辑（service、repository、grpc_server、run.go） |
| `internal/gateway/` | HTTP 边缘层 |
| `internal/kit/` | 平台能力（配置、etcd、NATS、Outbox、指标、链路） |
| `internal/orchestration/` | 跨域工作流（如管理员一键发布） |
| `protocol/proto/` | RPC 与事件契约 |
| `migrations/<db>/` | 各库 DDL（唯一 schema 来源） |
| `configs/` | 各服务 YAML |
| `scripts/` | 冒烟、契约、全量 API 测试 |

**练：**

```bash
go run github.com/magefile/mage proto   # 了解契约生成
go run github.com/magefile/mage test    # 单测 + 覆盖率门禁
```

---

### 阶段 1：HTTP 网关与用户域（约 2 小时）

**目标：** 理解一次 REST 请求如何被鉴权、转发到 gRPC。

**读代码顺序：**

1. `internal/gateway/router.go` — 路由分组、JWT 中间件
2. `internal/gateway/handler_auth.go`、`handler_user.go` — 注册/登录/地址
3. `internal/gateway/middleware/auth.go` — JWT 签发与校验
4. `internal/user/run.go` → `service.go` → `grpc_server.go`
5. `cmd/user-service/main.go` — 体会「薄入口」

**关键文件：**

```text
internal/gateway/router.go       # 路由表
internal/user/auth/service.go    # 密码哈希、登录逻辑
internal/user/cart/service.go    # 服务端购物车
migrations/user_db/              # users, addresses, cart_items
```

**练：**

```bash
# 注册并拿 JWT
curl -s http://localhost:18000/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"learn1","password":"demo123","nickname":"学习者"}'

# 带 JWT 查购物车
curl -s http://localhost:18000/cart -H "Authorization: Bearer <token>"
```

**文档：** [minimal-mall-api.md 阶段 1](./minimal-mall-api.md)、[api-reference.md](./api-reference.md)

---

### 阶段 2：商品目录与 gRPC 契约（约 2 小时）

**目标：** 理解 protobuf 契约、服务发现、网关如何调下游。

**读代码顺序：**

1. `protocol/proto/product/product.proto`
2. `internal/product/grpc_server.go` — pb 与 domain 转换
3. `internal/gateway/handler_catalog.go`、`handler_storefront.go`
4. `internal/kit/rpc_pool.go`、`etcd.go` — 连接池与发现
5. `internal/gateway/run.go` — 启动时 dial 各 gRPC client（含重试）

**概念：**

- 当前 `product_id` 即 SKU ID，兼容订单/库存键。
- 商品读多写少，可有 Redis 缓存（`repository_cache.go`）。
- 库存与商品**分库分服务**，见 [architecture.md 商品 vs 库存](./architecture.md)。

**练：**

```bash
curl -s http://localhost:18000/storefront/home | jq .
curl -s http://localhost:18000/products | jq .
```

**文档：** [product-catalog.md](./product-catalog.md)、[rpc-internal.md](./rpc-internal.md)

---

### 阶段 3：订单 Saga 与补偿（约 3 小时）⭐ 核心

**目标：** 掌握同步微服务编排、失败回滚、订单状态机。

**读代码顺序：**

1. `internal/order/ports.go` — 出站 Port 定义（面向接口）
2. `internal/order/client/grpc.go` — gRPC 适配器
3. `internal/order/service.go` — `CreateOrder` 全流程（**重点**）
4. `internal/order/wire/run.go` — 注入所有 Port + 启动 gRPC
5. `internal/gateway/handler_orders.go` — HTTP 绑定

**下单同步链路（简化）：**

```mermaid
sequenceDiagram
    participant G as api-gateway
    participant O as order-service
    participant U as user-service
    participant P as product-service
    participant I as inventory-service
    participant Pay as payment-service

    G->>O: CreateOrder (gRPC)
    O->>U: GetUser
    loop 每个 SKU
        O->>P: GetProduct (取价)
        O->>I: DeductStock
    end
    O->>O: 本地事务写 orders + order_items + outbox
    O->>Pay: CreatePayment
    O->>O: 更新状态 PAYMENT_PENDING
    O-->>G: order + payment
    Note over O: 成功后 CartPort.ClearCart
```

**状态流转：**

| 状态 | 含义 | 触发 |
|------|------|------|
| `STOCK_LOCKED` | 库存已扣，待支付 | 创建订单 |
| `PAYMENT_PENDING` | 支付单已创建 | 同上（事务内更新） |
| `PAID` | 已支付 | 支付成功事件 / CDC |

失败时 `order/service.go` 的 `rollback` 会调用 `inventory.RestoreStock` 回补。

**练：**

```bash
sh scripts/smoke.sh   # 观察下单与支付输出
# 在 Jaeger 搜 api-gateway，看 CreateOrder 子 span
```

**文档：** [minimal-mall-api.md 阶段 3～4](./minimal-mall-api.md)

---

### 阶段 4：Outbox 与领域事件（约 2 小时）

**目标：** 理解「数据库事务 + 可靠消息」模式。

**读代码顺序：**

1. `internal/kit/outbox.go` — 轮询 outbox 表、发布 NATS
2. `internal/events/outbox.go`、`contracts.go` — subject/stream 常量
3. `internal/order/outbox.go` — 订单创建了哪些事件
4. `internal/payment/service.go` — 支付成功写 outbox
5. `internal/analytics/projector.go` — 消费事件、投影读模型
6. `internal/notification/run.go` — 通知消费者（当前 mainly 日志）

**数据流：**

```text
order/payment 本地事务
  → INSERT business row + INSERT outbox row
  → outbox publisher 异步发 NATS
  → analytics / notification 消费
```

**练：**

- Grafana → Explore → Loki：`{service="order-service"} |= "outbox"`
- 支付后查 admin：`curl -H "X-Admin-Key: minimall-admin-key" http://localhost:18000/admin/overview`

**文档：** [layers.md 消息队列层](./layers.md)

---

### 阶段 5：CQRS 与 CDC（约 3 小时）

**目标：** 理解读写分离、双通道读模型、报表 API。

**读代码顺序：**

1. `docs/cqrs.md` — 双通道概念（先读文档）
2. `internal/analytics/service.go`、`repository_mysql.go`
3. `internal/cdc/syncer.go`、`handler.go` — binlog 解析与 UPSERT
4. `internal/readmodel/` — CDC 写入契约（解耦 cdc 与 analytics）
5. `internal/gateway/handler_admin_analytics.go`

**双通道对照：**

| 读表 | 主通道 | 用途 |
|------|--------|------|
| `order_read_model` | CDC + 事件 | 订单列表、筛选 |
| `order_item_read_model` | CDC | SKU 销量、评价校验 |
| `order_daily_stats` | 仅事件 | 日 GMV 趋势 |

**练：**

```bash
curl -H "X-Admin-Key: minimall-admin-key" \
  "http://localhost:18000/admin/orders?status=PAID&sortBy=amount&pageSize=5"
curl -H "X-Admin-Key: minimall-admin-key" \
  http://localhost:18000/admin/cdc/status
```

**文档：** [cqrs-cdc-requirements.md](./cqrs-cdc-requirements.md)

---

### 阶段 6：秒杀与高并发（约 2 小时）

**目标：** Redis 热路径、Lua 原子性、与订单集成。

**读代码顺序：**

1. `docs/flash-sale.md`
2. `internal/flashsale/service.go`、`repository_mysql.go`
3. `internal/gateway/handler_flashsale.go`
4. `internal/order/service.go` — `ReservationID` 分支

**流程摘要：**

1. 管理端创建活动 → `PublishActivity` 预热 Redis 库存；
2. 用户 `TryReserve` → Redis Lua 扣减 + 写预约记录；
3. 下单带 `reservationID`，order 校验价格与数量；
4. 支付/确认后 `ConfirmReservation`。

**练：**

- 后台 `/admin/publish` 勾选秒杀，或 `POST /admin/flash-sales`
- 前端首页「限时秒杀」抢购

---

### 阶段 7：可观测性与排障（约 2 小时）

**目标：** 会用 Metrics / Logs / Traces 三板斧。

**读：**

- [observability.md](./observability.md)

**常用操作：**

| 场景 | 做法 |
|------|------|
| 接口 500 | Loki 搜 `{service="api-gateway"} \|= "ERROR"`，拿 trace_id |
| 慢请求 | Jaeger 按 `api-gateway` 服务查 trace，看哪个 gRPC span 慢 |
| 服务挂了 | `curl localhost:18000/readyz`；`docker compose ps` |
| 指标 | Grafana 内置 dashboard；Prometheus `minimall_*` |
| DB 缺表 | 重启对应服务触发 Goose 迁移；见 [migrations.md](./migrations.md) |

**环境变量：** `MINIMALL_OBSERVABILITY_TRACINGENABLED=true` 等，由 `internal/kit/config.go` 绑定。

---

## 5. 与 OpenIM 的对照（有 IM 背景时）

若你熟悉 OpenIM，可对照 [README 对应表](../README.md#与-openim-的对应关系)：

| OpenIM | MiniMall |
|--------|----------|
| `cmd/openim-*` | `cmd/*-service` |
| `internal/api` | `internal/gateway` |
| `internal/rpc/*` | `internal/<domain>/` |
| `pkg/common/*` | `internal/kit` |
| Kafka | NATS |
| `protocol/` 独立模块 | 同 |

ADR 决策记录：[adr/0001-service-architecture.md](./adr/0001-service-architecture.md)

---

## 6. 动手实验清单

完成下列实验可视为「掌握本项目」：

- [ ] 用 `mage rebuild && mage up` 启动，11 个 Go 服务均为 Up
- [ ] 跑通 `scripts/test_integration.sh`（56/56 API）
- [ ] 在 Jaeger 里跟完一次 `POST /orders` 全链路
- [ ] 改 `product-service` 一个字段，走 `mage rebuild` 验证
- [ ] 新增一条 Goose 迁移，重启服务后表结构生效
- [ ] 修改 `protocol/proto` 后执行 `mage proto` 并理解生成代码位置
- [ ] 用 mock Port 给 `order/service_test.go` 加一条用例
- [ ] 解释 Outbox 与 CDC 各自解决什么问题
- [ ] 完成一次秒杀：reserve → order → pay
- [ ] 在 Grafana 看 `minimall_order_orders_total` 变化

---

## 7. 如何贡献 / 改代码

### 7.1 改 HTTP 接口

1. `internal/gateway/router.go` 注册路由
2. 新建或修改 `handler_*.go`
3. 更新 `docs/openapi.yaml` 与 [api-reference.md](./api-reference.md)
4. 跑 `scripts/contract_check.py` 与 `api_full_test.py`

### 7.2 改 gRPC 契约

1. 编辑 `protocol/proto/<domain>/*.proto`
2. `go run github.com/magefile/mage proto`
3. 改 `grpc_server.go` 与调用方 client
4. 必要时加 `migrations/`

### 7.3 改数据库

1. 在对应 `migrations/<db>/` 新增 `NNN_description.sql`
2. 重启该服务（启动时 Goose 自动迁移）
3. 更新 [migrations.md](./migrations.md)

### 7.4 新增微服务（进阶）

参考现有服务：`cmd/foo-service/main.go` + `internal/foo/run.go` + `configs/foo-service.yml` + `docker-compose.yml` + etcd 注册名。

---

## 8. 常见问题

### Q: 接口 502 / connection refused

网关启动时下游 gRPC 未就绪。`internal/gateway/run.go` 已有 dial 重试；确认 `docker compose ps` 全部 Up，必要时 `mage rebuild`。

### Q: 接口 404 但业务上「应该不存在」

检查 `internal/kit/errors/grpc.go` 是否正确把 gRPC 业务码映射为 HTTP 4xx（而非 500）。

### Q: 管理端订单列表为空 / 评价失败

读模型未同步。查 `GET /admin/cdc/status`；analytics projector 是否消费事件；`read_db.order_item_read_model` 是否有数据。

### Q: MySQL 表不存在

Compose 使用 tmpfs 时重启会丢数据。重启各 `*-service` 触发 Goose；或 `mage downvolumes` 后重新 `up`（**会清空数据**）。

### Q: Jaeger 无 trace

确认 `configs/api-gateway.yml` 的 `observability.tracingEnabled: true`，或环境变量 `MINIMALL_OBSERVABILITY_TRACINGENABLED=true`。

### Q: 429 Too Many Requests

网关 Redis 限流。开发环境见 `configs/api-gateway.yml` 的 `rateLimit`；批量测试时适当 sleep 或调高限额。

---

## 9. 文档索引（按需深入）

| 文档 | 内容 |
|------|------|
| [architecture.md](./architecture.md) | 微服务地图、库隔离、演进路线 |
| [backend-architecture.md](./backend-architecture.md) | 分层、Port/Adapter、编排边界 |
| [layers.md](./layers.md) | 四层架构（网关/治理/存储/消息） |
| [minimal-mall-api.md](./minimal-mall-api.md) | 五阶段业务 API 与前端映射 |
| [api-reference.md](./api-reference.md) | HTTP 接口速查 |
| [openapi.yaml](./openapi.yaml) | OpenAPI 3.1 机器可读规范 |
| [cqrs.md](./cqrs.md) | CQRS 双通道 |
| [flash-sale.md](./flash-sale.md) | 秒杀设计 |
| [observability.md](./observability.md) | 指标/日志/链路 |
| [testing.md](./testing.md) | 测试金字塔与覆盖率 |
| [development.md](./development.md) | 开发命令与环境 |
| [frontend-architecture.md](./frontend-architecture.md) | 前端结构 |
| [CONTRIBUTING.md](../CONTRIBUTING.md) | 贡献流程 |

---

## 10. 建议学习时长

| 深度 | 时间 | 产出 |
|------|------|------|
| 浏览 | 0.5 天 | 能跑 smoke、懂服务列表 |
| 入门 | 2～3 天 | 跟完阶段 1～4，能改用户/商品/订单 |
| 进阶 | 1 周 | 理解 CQRS/CDC/秒杀，能排障与加接口 |
| 精通 | 2+ 周 | 能设计新域服务、压测、演进架构 |

祝学习顺利。遇到具体问题，优先：`test_integration.sh` → Loki 日志 → Jaeger 链路 → 对应 `internal/<domain>/service.go`。
