# 可观测性层（Observability）

分布式系统依赖 **Metrics、Logs、Traces** 三支柱。MiniMall Lab 在 Compose 中提供可运行的参考栈。

## 架构一览

| 支柱 | 组件 | 端口（宿主机） | 职责 |
|------|------|----------------|------|
| Metrics | Prometheus + Grafana | `29090` / `3000` | QPS、P99 延迟、告警规则 |
| Traces | OpenTelemetry → Jaeger | `16686` | 跨网关与 gRPC 的调用链 |
| Logs | Promtail → Loki → Grafana | `3100`（Loki 内部） | 容器 JSON 日志聚合查询 |

## 应用侧埋点

- **指标**：`internal/kit/metrics.go` — `minimall_http_request_duration_seconds`、`minimall_grpc_server_handling_seconds` 等
- **链路**：`internal/kit/trace.go` — OTLP 导出；gRPC `otelgrpc`、网关 `otelgin`
- **日志**：`slog` JSON + `trace_id` 字段（与 Trace 上下文对齐）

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

生产环境可接 Alertmanager 推送钉钉/Slack/PagerDuty。
