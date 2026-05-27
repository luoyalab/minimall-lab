# CQRS 架构说明

MiniMall 对**复杂统计、报表、多维筛选排序**采用 CQRS：命令侧保持事务一致性，查询侧通过**双通道**构建读模型。

## 边界划分

| 侧 | 服务 | 数据库 | 职责 |
| --- | --- | --- | --- |
| **Command** | `order-service`、`payment-service`、`product-service` 等 | 各域逻辑库 | 下单、支付、库存等业务写入 |
| **Query** | `analytics-service` | `read_db` | 报表 API、筛选排序 |
| **CDC** | `cdc-sync-service` | 读 `order_db`/`payment_db` binlog → 写 `read_db` | 行级镜像、SKU 明细、对账补数 |

命令侧**不**为管理报表做跨库联表；所有读流量走 `analytics-service`。

## 双通道数据流

```text
通道 A — 领域事件（低延迟聚合）
  order/payment → Outbox → NATS → analytics Projector
  → order_read_model（语义投影）
  → order_daily_stats（日聚合，仅事件写入）

通道 B — Binlog CDC（完整行级同步）
  order_db.orders / order_items + payment_db.payments
  → MySQL ROW binlog → cdc-sync-service
  → order_read_model + order_item_read_model（幂等 UPSERT）
  → cdc_checkpoint（位点）
```

| 读表 | 主通道 | 说明 |
| --- | --- | --- |
| `order_read_model` | CDC 为准 | 与源表行一致；事件通道可加速但 CDC 可对账 |
| `order_item_read_model` | CDC | SKU 销量报表 |
| `order_daily_stats` | 事件 | CDC **不**写入，避免双计 |

完整需求说明见 [cqrs-cdc-requirements.md](cqrs-cdc-requirements.md)。

## 查询 API

经 **api-gateway**（需 `X-Admin-Key`）：

| HTTP | gRPC | 说明 |
| --- | --- | --- |
| `GET /admin/overview` | `Overview` | 总订单数、已支付数、GMV |
| `GET /admin/orders` | `ListOrders` | 多维筛选 + 排序 + 分页 |
| `GET /admin/stats/daily` | `DailyStats` | 按日趋势（事件聚合） |
| `GET /admin/products/sales` | `ProductSales` | SKU 销量排行（CDC 明细） |
| `GET /admin/cdc/status` | `CDCStatus` | Binlog 位点与新鲜度 |

### 订单列表参数

| 参数 | 说明 |
| --- | --- |
| `userID` | 按用户过滤 |
| `status` | 如 `PAYMENT_PENDING`、`PAID` |
| `createdFrom` / `createdTo` | Unix 秒 |
| `sortBy` | `created_at`、`amount`、`status` |
| `sortOrder` | `desc`、`asc` |
| `page` / `pageSize` | 默认 1 / 20，最大 100 |

```bash
curl -H "X-Admin-Key: minimall-admin-key" \
  "http://localhost:18000/admin/orders?status=PAID&sortBy=amount&sortOrder=desc"
curl -H "X-Admin-Key: minimall-admin-key" \
  "http://localhost:18000/admin/products/sales?limit=10"
curl -H "X-Admin-Key: minimall-admin-key" \
  "http://localhost:18000/admin/cdc/status"
```

## 运维

- **冷启动**：无 checkpoint 时 SQL 全量 bootstrap，再追 binlog
- **重建**：`TRUNCATE` 读表 + `DELETE FROM cdc_checkpoint` + 重启 `cdc-sync-service`
- **指标**：`minimall_cdc_rows_applied_total`、`minimall_cdc_binlog_pos`
- MySQL 需开启：`log-bin`、`binlog_format=ROW`（见 `docker-compose.yml`）

契约：`protocol/proto/analytics/analytics.proto`、`protocol/proto/events/events.proto`。
