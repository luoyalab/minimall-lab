# 开发指南

## 环境要求

- `go.mod` 中声明的 Go 版本
- Docker 与 Docker Compose
- `protoc`
- `protoc-gen-go`
- `protoc-gen-go-grpc`

## 常用命令

```bash
go run github.com/magefile/mage proto
go run github.com/magefile/mage test
go run github.com/magefile/mage build
go run github.com/magefile/mage up          # 启动，不重新编译镜像（可反复执行）
go run github.com/magefile/mage rebuild     # 改代码后：编译共享镜像并重建容器
go run github.com/magefile/mage prune       # 释放 Docker 构建缓存与悬空镜像
```

本地构建产物输出到 `bin/`（已 gitignore）。

### Docker 磁盘占用

旧版 `mage up` 每次 `--build` 会并行构建 8 个镜像，重复 `go mod download` 与编译，两次即可占满数十 GB 构建缓存与悬空镜像。

- 日常启动用 **`mage up`**；仅改 Go 代码后用 **`mage rebuild`**（单镜像一次编译，并 `image prune` 清理悬空层）。
- 磁盘已满时先 **`mage prune`**，必要时：`docker system prune -a`（会删掉未使用的镜像，慎用）。

清空数据库卷（MySQL tmpfs、MinIO 等）：`go run github.com/magefile/mage downvolumes`。

## 重新生成 Protobuf

```bash
sh scripts/proto_check.sh
```

协议检查会执行 Buf lint、可用时执行 breaking-change 检查、通过 Mage 重新生成代码，并校验 `protocol/gen/go/pb` 没有未提交差异。

当前 Buf 配置对历史 RPC 命名保留了显式例外。新增 RPC 优先使用 `<Method>Request` / `<Method>Response`，并避免多个 RPC 复用同一个业务实体作为响应。

## 测试

单元测试、覆盖率门禁、契约检查与集成冒烟见 **[testing.md](./testing.md)**。

```bash
go run github.com/magefile/mage test          # 单测 + 覆盖率 + 契约
go run github.com/magefile/mage testintegration  # Docker 栈端到端
```

## 冒烟测试

```bash
sh scripts/smoke.sh
```

对返回的订单支付并查看统计：

```bash
curl -X POST http://localhost:18000/payments/{orderID}/pay
curl http://localhost:18000/admin/overview
```

## 健康检查

- 存活：`GET /healthz`
- 就绪：`GET /readyz`（探测 MySQL / etcd / NATS 等已配置依赖）
- 指标：`GET /metrics`

### 压测命令（k6）

```bash
go run github.com/magefile/mage loadlogin
go run github.com/magefile/mage loadflashsale
go run github.com/magefile/mage loadorder
go run github.com/magefile/mage loadmixed
go run github.com/magefile/mage loadsoak
```
