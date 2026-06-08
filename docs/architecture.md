# MiniMall 微服务架构

本文档说明本仓库与常见电商微服务拆分原则的对应关系，以及演进路线。

## 三大铁律（本仓库实践）

### 1. Database-per-service（库隔离）

| 服务 | 数据库 | 职责 |
|------|--------|------|
| `user-service` | `user_db` | 用户基础信息 |
| `product-service` | `product_db` | 商品目录（名称、价格、图片） |
| `inventory-service` | `inventory_db` | SKU/商品库存数量、扣减、回滚 |
| `order-service` | `order_db` | 订单、明细、Outbox |
| `payment-service` | `payment_db` | 支付流水、Outbox |
| `read_db` | analytics / rating / CDC | CQRS 读模型、评价、CDC 同步 |
| `flash-sale-service` | `flash_sale_db` | 秒杀活动配置、预约凭证；热路径库存 Redis + Lua |

**禁止**跨服务直连对方库。例如订单查价格必须 gRPC 调 `product-service`，扣库存必须调 `inventory-service`。

### 2. 单向依赖（无循环调用）

```text
api-gateway
  → user / product / inventory / order / payment / analytics / rating / flash-sale

order-service
  → user-service      （校验用户）
  → product-service   （校验商品、取价）
  → inventory-service （锁/扣库存）
  → payment-service   （创建支付）

product-service  → 不调用 order / inventory
inventory-service → 不调用 product / order
```

### 3. 异步解耦（MQ + Outbox）

同步链路（下单）：网关 → 订单编排 → 商品/库存/支付 RPC。

支付成功后**不同步**串联改订单、扣库存、发通知，而是：

```text
payment-service: 本地事务 PAID + outbox PaymentSucceeded
  → NATS order.events
  → analytics-service（读模型 PAID）
  → notification-service（日志/未来推送）
```

CDC（`cdc-sync-service`）从 `order_db` / `payment_db` binlog 同步到 `read_db`，与事件投影双通道互补。

接口与分层约定见 **[backend-architecture.md](./backend-architecture.md)**。

## 商品 vs 库存：为何分离

| 维度 | product-service | inventory-service |
|------|-----------------|-------------------|
| 关注点 | 展示属性（标题、价格、图） | 数量与并发写 |
| 读写特征 | 读多写少，Redis 缓存目录 | 写密集，行锁/Redis 扣减锁 |
| 故障隔离 | 浏览详情可独立可用 | 抢购冲垮时不拖垮商品浏览 |

当前实现：库存键为 `product_id`（可演进为 `sku_id`），扣减在下单时同步完成（`STOCK_LOCKED`），支付通过事件更新读侧。

## 服务地图

### 核心业务（已有 / 部分）

| 领域 | 服务 | 状态 |
|------|------|------|
| 商品 | `product-service` | ✅ 类目/品牌/SPU/SKU；`product_id`=SKU，兼容订单/库存 |
| 库存 | `inventory-service` | ✅ 独立库与 gRPC |
| 用户 | `user-service` | ✅ 认证、地址、服务端购物车 |
| 订单 | `order-service` | ✅ 创建/查询/状态机；下单后清购物车（CartPort） |
| 支付 | `payment-service` | ✅ Mock 支付 + Outbox |
| 秒杀 | `flash-sale-service` | ✅ Redis 原子扣减、幂等预约、独立 `flash_sale_db` |
| 购物车 | `user-service`（购物车表） | ✅ 服务端 API；演进可拆 cart-service |
| 营销/券 | — | ❌ 待做 |
| 物流 | — | ❌ |
| 评价 | `rating-service` | ✅ 树形回复，已购校验 |

### 支撑服务

| 服务 | 职责 |
|------|------|
| `api-gateway` | HTTP 入口、JWT、限流 |
| `notification-service` | NATS 消费（待接短信/邮件） |
| `analytics-service` | CQRS 查询、报表 |
| `cdc-sync-service` | Binlog → read_db |

## 推荐演进顺序

1. **搜索/ES**：商品目录同步到 Elasticsearch
2. **库存预留**：`reserve` / `confirm` / `release` 替代下单即扣；支付成功事件确认扣减
3. **购物车**：Redis + 独立 cart-service
4. **物流**：fulfillment-service + 订单状态 `SHIPPED` / `COMPLETED`
5. **搜索**：Elasticsearch 同步商品目录（非库存）

## 本地启动

```bash
go run github.com/magefile/mage rebuild
go run github.com/magefile/mage up
```

API：`http://localhost:18000`
