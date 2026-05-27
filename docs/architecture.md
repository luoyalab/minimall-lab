# 架构说明

MiniMall 采用显式服务归属、强类型契约、独立数据库 schema 与可观测的运行时边界。

## 运行时拓扑

```text
Client
  -> api-gateway（Gin）
  -> 经 etcd 发现的 gRPC 服务
  -> 各域 MySQL 逻辑库
  -> 事务性 Outbox
  -> NATS 主题
  -> 读模型与通知消费者
```

## 服务边界

| 服务 | 负责领域 | 数据库 |
| --- | --- | --- |
| user-service | 用户资料生命周期 | `user_db` |
| product-service | 商品目录与库存（行级锁扣减） | `product_db` |
| order-service | 订单编排与 Outbox | `order_db` |
| payment-service | 支付生命周期与 Outbox | `payment_db` |
| analytics-service | CQRS 查询侧：事件投影 + 报表/筛选/排序 | `read_db` |
| notification-service | 异步通知副作用 | 无 |

各服务启动时仅执行自己的 `migrations/<db>`。`goose_db_version` 表位于各服务自有库内，DDL 版本状态按服务边界隔离。

## 契约边界

所有 gRPC 与集成事件契约位于独立 `protocol` 模块：

```text
protocol/proto/<domain>/*.proto   # 同步 RPC
protocol/proto/events/*.proto     # 异步集成
  -> protocol/gen/go/pb
  -> 由 api-gateway 与各 RPC 服务引用
```

主服务模块不在 `internal/` 下维护生成的传输代码。这与生产实践一致：API 契约与实现解耦，可供 SDK、网关、测试及其他服务独立消费。

订单服务通过 `internal/order/client` 以类型化 gRPC 客户端编排下游，而非共享领域 struct 或动态 map 调用。

## 同步与异步流程

订单创建在订单持久化完成前为同步链路：

```text
api-gateway
  -> order-service
     -> user-service
     -> product-service（查价 + 扣库存）
     -> payment-service
```

事件经事务性 Outbox 投递：

```text
领域事务
  -> 写入聚合
  -> 写入 outbox_events
  -> 后台发布器
  -> NATS order.events
  -> analytics-service / notification-service
```

事件 payload 使用 `events.proto` 定义的消息，经 `protojson` 序列化；消费者按 `event_type` 反序列化对应消息类型。

CQRS 查询侧设计（读模型、聚合表、管理端 API）见 [cqrs.md](cqrs.md)。

## 为何选用 MySQL

电商场景以关系型、事务性数据为主：订单、支付、库存与唯一约束。在此类场景下 MySQL 比文档库更合适。项目先采用逻辑库隔离；后续可在不改变服务归属的前提下拆分为物理库。

## 为何选用 NATS

NATS 适合当前规模的服务套件，足以支撑领域事件扇出，使团队能聚焦服务边界、Outbox 语义与消费者读模型。生产环境可演进为 JetStream 等持久化方案。
