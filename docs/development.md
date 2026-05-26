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
go run github.com/magefile/mage up
```

本地构建产物输出到 `bin/`（已 gitignore）。

## 重新生成 Protobuf

```bash
go run github.com/magefile/mage proto
```

生成代码已纳入版本库，日常构建无需安装 protoc。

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
