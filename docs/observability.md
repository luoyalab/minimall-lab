# 可观测性层（Observability）

分布式系统依赖 **Metrics、Logs、Traces** 三支柱。MiniMall Lab 在 Compose 中提供可运行的参考栈。

## 架构一览

| 支柱 | 组件 | 端口（宿主机） | 职责 |
|------|------|----------------|------|
| Metrics | Prometheus + Grafana | `29090` / `3000` | QPS、P99 延迟、告警规则 |
| Traces | OpenTelemetry → Jaeger | `16686` | 跨网关与 gRPC 的调用链 |
| Logs | Promtail → Loki → Grafana | `3100`（Loki 内部） | 容器 JSON 日志聚合查询 |

## 应用侧埋点

- **平台指标**：`internal/kit/metrics.go`（HTTP/gRPC）、`system_metrics.go`（DB/Redis）+ Go `go_*` / `process_*`
- **业务指标**：各微服务自有 `metrics.go`（如 `internal/order/metrics.go`），注册到本进程 `kit.Metrics.Registerer()`，**不**集中在 kit
- **链路**：`internal/kit/trace.go` — OTLP 导出；gRPC `otelgrpc`、网关 `otelgin`
- **日志**：`slog` JSON + `trace_id` 字段（与 Trace 上下文对齐）

## Metrics 指标清单

所有自定义指标均带标签 **`service`**（服务名）。

### 系统 / 运行时

| 指标 | 类型 | 说明 |
|------|------|------|
| `go_*` | 多种 | Go 运行时（goroutine、GC、内存等） |
| `process_*` | 多种 | 进程 CPU、内存、文件描述符等 |
| `minimall_db_pool_connections` | Gauge | MySQL 连接池，`state=open\|in_use\|idle\|max_open` |
| `minimall_db_pool_wait_total` | Counter | 等待空闲连接累计次数 |
| `minimall_redis_up` | Gauge | Redis 可达性（1=正常，仅配置 Redis 的服务） |

### 请求 / RPC（RED）

| 指标 | 类型 | 标签 | 说明 |
|------|------|------|------|
| `minimall_requests_total` | Counter | `service` | HTTP 请求总数 |
| `minimall_http_request_duration_seconds` | Histogram | `method`, `path`, `status` | HTTP 延迟 |
| `minimall_grpc_requests_total` | Counter | `method`, `code` | gRPC 调用次数 |
| `minimall_grpc_server_handling_seconds` | Histogram | `method`, `code` | gRPC 延迟 |

### 业务（按服务拆分，定义在各域 `metrics.go`）

| 服务 | 指标前缀 / 示例 | 定义位置 |
|------|-----------------|----------|
| order-service | `minimall_order_orders_total`, `minimall_order_amount_cents`, `minimall_order_outbox_published_total` | `internal/order/metrics.go` |
| payment-service | `minimall_payment_operations_total`, `minimall_payment_outbox_published_total` | `internal/payment/metrics.go` |
| user-service | `minimall_user_operations_total` | `internal/user/metrics.go` |
| product-service | `minimall_product_operations_total`（含 `stock_*` 操作） | `internal/product/metrics.go` |
| analytics-service | `minimall_analytics_events_consumed_total` | `internal/analytics/metrics.go` |
| cdc-sync-service | `minimall_cdc_rows_applied_total`, `minimall_cdc_binlog_pos` | `internal/cdc/metrics.go` |
| notification-service | `minimall_notification_events_consumed_total`, `minimall_notification_sent_total` | `internal/notification/metrics.go` |
| api-gateway | `minimall_gateway_auth_total`, `minimall_gateway_rate_limited_total` | `internal/gateway/metrics.go` |

跨服务聚合时在 PromQL 用 `sum(...) by (service)` 或 Grafana 多曲线；指标名带域前缀，避免单文件「全家桶」违背微服务边界。

配置（可用环境变量覆盖）：

```yaml
observability:
  tracingEnabled: true
  otlpEndpoint: jaeger:4317
  tracingInsecure: true
```

Compose 中为各业务服务注入 `MINIMALL_OBSERVABILITY_*` 与 `LOG_FORMAT=json`。

## 本地使用

```bash
mage up
```

| 入口 | URL |
|------|-----|
| Grafana | http://localhost:3000 （admin / minimall） |
| Prometheus | http://localhost:29090 |
| Jaeger UI | http://localhost:16686 |

Grafana 已预置 Prometheus、Loki、Jaeger、**MySQL（只读）** 数据源与看板：

| 看板 | 内容 |
|------|------|
| **MiniMall Overview** | 应用 QPS、延迟、订单/支付业务指标 |
| **Infrastructure** | MySQL / Redis / NATS exporter 指标 + 应用侧 DB 池 / Redis 探活 |
| **Business SQL** | 基于 MySQL 数据源的只读 `SELECT` 面板（订单、商品统计） |

### 中间件监控（Exporter）

Compose 额外拉起 Prometheus exporter，由 Prometheus 抓取后在 Grafana 展示：

| 组件 | Exporter | Prometheus job | 典型指标 |
|------|----------|----------------|----------|
| MySQL | `mysqld-exporter:9104` | `mysqld` | 连接数、QPS、慢查询 |
| Redis | `redis-exporter:9121` | `redis` | 内存、客户端数、命令速率 |
| NATS | `nats-exporter:7777` | `nats` | 连接数、入站/出站消息速率 |

应用进程内另有 `minimall_db_pool_*`、`minimall_redis_up`（见 Overview / Infrastructure 看板），反映**业务服务视角**的连接池与 Redis 可达性，与 exporter 互补。

### 在 Grafana 里执行 SQL

**可以（只读 SELECT）**，不适合当作 DBA 控制台：

1. 数据源 **MySQL** 使用 `grafana` 用户（`deployments/mysql/03-grafana-ro.sql`，仅 `SELECT` 权限）
2. **Explore** → 选 MySQL → 写 `SELECT` 查询 → Run query
3. 或打开 **Business SQL** 看板，复制面板查询后修改

限制：

- 仅支持 **SELECT**（无 `INSERT/UPDATE/DELETE/DDL`）
- 复杂运维（锁分析、执行计划调优）请用 `mysql` CLI / 专业客户端
- 跨库查询需写全名：`read_db.order_read_model`

示例（Explore）：

```sql
SELECT status, COUNT(*) AS n
FROM read_db.order_read_model
GROUP BY status;
```

### 在 Grafana 里查 Redis 键值

**不能像 `redis-cli` 那样随意执行命令。**

| 能力 | Grafana | 推荐工具 |
|------|---------|----------|
| Redis 性能指标（内存、QPS、连接） | ✅ `redis-exporter` + Infrastructure 看板 | — |
| `GET key` / `KEYS *` / 任意命令 | ❌ 无内置支持 | `redis-cli -p 26379` |
| 可视化键浏览 | 需第三方插件，功能有限 | [Redis Insight](https://redis.io/insight/) |

本地快速查 Redis：

```bash
docker compose exec redis redis-cli INFO memory
docker compose exec redis redis-cli GET 'storefront:current_flash_activity_id'
```

若需在浏览器里查键，可另行添加 Redis Insight 容器（本仓库未默认启用）。

### 中间件原生控制台（非 Grafana）

| 组件 | 地址 | 用途 |
|------|------|------|
| Prometheus | http://localhost:29090 | PromQL、抓取目标状态 |
| NATS monitoring | http://localhost:8222/varz | 连接/消息快照 |
| MySQL | `localhost:3307` | `mysql -uroot -pminimall` |
| Redis | `localhost:26379` | `redis-cli` |

### 排查一条请求

1. 网关响应头 `X-Trace-ID` 或 Jaeger 中按 `service=api-gateway` 搜索
2. Grafana → Explore → Loki：`{service="order-service"} |= "trace_id"`
3. Prometheus：`histogram_quantile(0.99, rate(minimall_http_request_duration_seconds_bucket[5m]))`

## 告警

`deployments/prometheus/alerts.yml` 示例规则：

- HTTP 5xx 比例 > 5%
- P99 延迟 > 2s
- 抓取目标 `up == 0`
- 支付成功率 < 90%
- 下单失败率 > 20%

生产环境可接 Alertmanager 推送钉钉/Slack/PagerDuty。
