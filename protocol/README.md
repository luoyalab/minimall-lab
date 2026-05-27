# MiniMall Protocol

本模块维护 MiniMall 对外的 gRPC 契约与异步集成事件契约。

```text
proto/<domain>/*.proto    # RPC 服务定义（库存 RPC 在 product.proto）
proto/events/*.proto      # 领域事件（Outbox / NATS）
  -> gen/go/pb
```

服务实现通过 `minimall-protocol/gen/go/pb` 依赖本模块。请将**传输契约**放在此处，将**业务实现**保留在主服务模块的 `internal/<domain>/` 中。
