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

Grafana 已预置 Prometheus、Loki、Jaeger 数据源与 **MiniMall Overview** 看板。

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
