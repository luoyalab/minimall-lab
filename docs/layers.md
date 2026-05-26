# 四层生产架构实现说明

MiniMall Lab 在本地 Compose 环境中落地了四层架构的**可运行组件**，而非仅文档对照。

## 1. 流量网关层

| 组件 | 实现 | 说明 |
|------|------|------|
| L7 入口 | `deployments/nginx/nginx.conf` + Compose `nginx` | 对外 `http://localhost:18000`，限流、反向代理到 `api-gateway` |
| 业务网关 | `cmd/api-gateway` + `internal/gateway` | Gin 路由、gRPC 编排、链路追踪头 |
| JWT | `internal/gateway/middleware/auth.go` | `POST /auth/token` 签发；订单/支付等写操作需 `Authorization: Bearer` |
| Redis 限流 | `middleware/ratelimit.go` | 按客户端 IP 秒级计数，超限返回 429 |
| 管理端鉴权 | `middleware/admin.go` | `/admin/*` 需请求头 `X-Admin-Key` |

配置见 `configs/api-gateway.yml` 的 `gateway` 段。

## 2. 服务治理层

| 组件 | 实现 | 说明 |
|------|------|------|
| 服务发现 | `internal/kit/etcd.go` | gRPC 地址注册到 etcd，网关通过 `RPCPool` 轮询调用 |
| 动态配置 | `internal/kit/etcd_config.go` + `gateway/settings.go` | 监听 etcd 键 `/minimall/runtime/gateway`，热更新限流/JWT 等参数 |
| 健康检查 | `internal/kit/http.go` | 各服务 `/healthz`、`/readyz`（含 MySQL、etcd、NATS、Redis 依赖） |
| 可观测性 | Prometheus + Grafana + Jaeger + Loki/PLG | 见 [observability.md](observability.md) |

## 3. 存储与缓存层

| 组件 | 实现 | 说明 |
|------|------|------|
| MySQL | 各域 `migrations/*` + goose | 业务主库，Outbox 表支持可靠投递 |
| Redis | `internal/kit/redis.go` | 网关限流；商品读缓存（`product/repository_cache.go`）；库存扣减分布式锁 |
| MinIO | `internal/kit/minio.go` | 商品图片对象存储，预签名上传/下载 URL |

商品图片流程：`GetImageUploadURL` → 客户端 PUT MinIO → `ConfirmProductImage`。

## 4. 消息队列层

| 组件 | 实现 | 说明 |
|------|------|------|
| NATS 连接 | `internal/kit/nats_client.go` | Bootstrap 仅建连，不绑定 Core / JetStream |
| Core NATS | `internal/kit/nats_core.go` | 各服务 `nats.mode: core` 时使用，适合可丢通知 |
| JetStream | `internal/kit/nats_jetstream.go` | `nats.mode: jetstream` 时由业务装配 Stream |
| 领域装配 | `internal/events/messaging.go` | 订单事件 subject/stream 常量 + 按配置选总线 |
| 可靠发布 | `internal/kit/outbox.go` | 订单/支付在 `main` 中注入所选 `EventPublisher` |
| 消费 | analytics / notification | 在 `main` 中注入所选 `EventSubscriber` |

**约定**：生产方与消费者 `nats.mode` 须一致。Stream 名 `ORDER_EVENTS` 与主题 `order.events` 定义在 `internal/events/contracts.go`，不写入 YAML（避免多服务配错不一致）。

配置示例：

```yaml
nats:
  url: "nats://nats:4222"
  mode: jetstream   # 或 core
```

NATS 启动参数：`-js -sd /data`（持久化卷 `nats-data`）。

## 本地验证

```bash
mage up
# 获取 JWT
curl -sS -X POST http://localhost:18000/auth/token \
  -H 'Content-Type: application/json' -d '{"userID":"u1"}'
# 管理端概览
curl -sS http://localhost:18000/admin/overview -H 'X-Admin-Key: minimall-admin-key'
```

完整冒烟见 `scripts/smoke.sh`。
