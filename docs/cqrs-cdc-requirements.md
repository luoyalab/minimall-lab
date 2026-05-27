# 大型电商 CDC + CQRS 需求说明

本文档描述 MiniMall 在**大型电商**场景下的查询侧架构需求，以及本仓库的实现映射。

## 1. 业务背景

| 维度 | 典型规模 | 查询侧挑战 |
| --- | --- | --- |
| 交易 | 千万级日订单 | 订单列表、状态筛选、多维排序 |
| 商品 | 百万 SKU | 按 SKU/类目销量、GMV 排行 |
| 支付 | 多支付渠道 | 支付状态与订单状态最终一致 |
| 报表 | T+0 / 近实时 | 大盘、日报、活动复盘 |
| 合规 | 审计、对账 | 读模型需可追溯到源库行变更 |

命令侧（各域服务 + 独立库）保证写入一致性；**查询侧不得跨库 JOIN 命令库**。

## 2. 架构目标

### 2.1 双通道同步（推荐生产形态）

```text
通道 A — 领域事件（低延迟）
  Outbox → NATS → analytics Projector
  适用：日聚合、通知、近实时大盘

通道 B — Binlog CDC（完整、可回放）
  MySQL ROW binlog → cdc-sync-service → read_db
  适用：订单/明细/支付行级镜像、对账、补数、绕过服务的脏写修复
```

| 能力 | 事件通道 | CDC 通道 |
| --- | --- | --- |
| 延迟 | 秒级 | 秒级～分钟级（可接受） |
| 语义 | 业务事件（OrderCreated） | 表行 INSERT/UPDATE/DELETE |
| 覆盖 | 仅显式发布的事件 | 源表全部行变更 |
| 回溯 | 按消息 offset 重放 | 按 binlog 位点 + 全量 bootstrap |
| 聚合表 | 适合增量计数 | 本实现不重复写日聚合（避免双计） |

**读模型分工**

- `order_read_model`、`order_item_read_model`：**以 CDC 为准**（与 `order_db` / `payment_db` 行一致）
- `order_daily_stats`：**以领域事件增量为准**（CDC 不写入，避免与事件双计）

### 2.2 必须满足的非功能需求

| ID | 需求 | 实现 |
| --- | --- | --- |
| NFR-1 | 至少一次投递 + 幂等 | 读表 UPSERT 主键；支付改 PAID 前检查旧状态 |
| NFR-2 | 可恢复位点 | `read_db.cdc_checkpoint` 存 binlog file/pos |
| NFR-3 | 冷启动全量 | 无位点时 SQL 全量拷贝再追 binlog |
| NFR-4 | 可观测 | `minimall_cdc_*` 指标 + 日志 |
| NFR-5 | 表级过滤 | 仅同步 `orders` / `order_items` / `payments` |

## 3. 数据范围

### 3.1 源库（Command Store）

| 库 | 表 | 同步动作 |
| --- | --- | --- |
| `order_db` | `orders` | UPSERT → `order_read_model` |
| `order_db` | `order_items` | UPSERT → `order_item_read_model` |
| `payment_db` | `payments` | UPDATE PAID → 更新订单读模型支付字段 |

不同步 `outbox_events`（基础设施表）。

### 3.2 查询库（Read Store）

见 [cqrs.md](cqrs.md) 与 `migrations/read_db/003_cdc.sql`。

## 4. 查询 API（CQRS 读侧）

| API | 场景 |
| --- | --- |
| `GET /admin/overview` | 运营大盘 |
| `GET /admin/orders` | 多维筛选排序订单列表 |
| `GET /admin/stats/daily` | 按日趋势 |
| `GET /admin/products/sales` | SKU 销量排行（来自 CDC 明细） |
| `GET /admin/cdc/status` | CDC 位点与运行状态（运维） |

## 5. 运维与对账

1. **延迟**：对比 `cdc_checkpoint.updated_at` 与源库 `SHOW MASTER STATUS`
2. **对账**：`COUNT(*)` 抽样 `order_db.orders` vs `read_db.order_read_model`
3. **重建**：清空读表 + 删除 checkpoint → 重启 `cdc-sync-service` 触发全量 + 增量
4. **扩缩容**：CDC 单实例消费（按库位点）；大规模可拆为 Debezium + Kafka 多分区

## 6. 演进路线（超出本仓库 MVP）

- 接入 Canal / Debezium 集群化
- 读库迁 ClickHouse 做 OLAP
- 按类目/地区物化宽表
- CDC 与事件双写一致性校验定时任务

实现代码：`cmd/cdc-sync-service`、`internal/cdc/`。
