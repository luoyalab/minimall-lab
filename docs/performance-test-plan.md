# 性能压测方案（秒杀/下单/登录）

## 1. 目标

- 验证高并发下系统可用性与稳定性。
- 验证关键业务正确性：不超卖、不重复扣减、状态机收敛。
- 给出容量基线和告警阈值，支持上线评审。

## 2. 压测分层

| 层级 | 目标 | 工具 |
| --- | --- | --- |
| 单接口基线 | 找登录、下单、秒杀接口单点能力 | `k6` |
| 业务链路 | 登录 -> 下单 -> 支付 -> 查询真实流量比例 | `k6` |
| 峰值冲击 | 秒杀突发并发冲高行为 | `k6` |
| 长稳 Soak | 中高负载 30m~8h 资源泄漏与积压 | `k6` + 观测平台 |
| 故障注入 | Redis/MySQL 抖动下退化与恢复 | 结合 compose 手动注入 |

## 3. 脚本与命令

压测脚本位于 `scripts/load/`：

- `login.js`
- `flashsale.js`
- `order.js`
- `mixed.js`
- `soak.js`

执行方式（Docker 运行 k6）：

```bash
go run github.com/magefile/mage loadlogin
go run github.com/magefile/mage loadflashsale
go run github.com/magefile/mage loadorder
go run github.com/magefile/mage loadmixed
go run github.com/magefile/mage loadsoak
```

可选环境变量：

- `BASE_URL`（默认 `http://localhost:18000`）
- `ADMIN_KEY`（默认 `minimall-admin-key`）
- 脚本级变量（如 `ORDER_RATE`、`SOAK_DURATION`、`FLASH_ACTIVITY_ID`）

## 4. 建议阈值（首版）

| 场景 | 指标 | 目标 |
| --- | --- | --- |
| 登录 | `p95` | < 80ms |
| 秒杀预约 | `p95` | < 180ms |
| 下单 | `p95` | < 250ms |
| 全局失败率 | `http_req_failed` | < 2% |

> 以上为初始阈值，需结合机器规格与真实容量迭代。

## 5. 业务正确性校验

压测期间/结束后必须检查：

- 库存未出现负数。
- 秒杀预约状态 `reserved/confirmed/cancelled` 与订单状态一致。
- `PAYMENT_PENDING` 超时订单可被补偿线程收敛到 `CANCELLED`。
- `compensation_tasks` 不长期积压。

## 6. 观测看板

建议同时观察：

- 网关：QPS、`p95/p99`、`429`、`5xx`
- Redis：命令延迟、错误率、内存
- MySQL：慢查询、锁等待、连接数
- NATS：消费者积压/重试
- 业务：订单状态分布、补偿任务 pending

## 7. 标准执行流程

1. 启动全套依赖：`mage up`
2. 执行契约冒烟：`mage contractsmoke`
3. 执行单接口基线（login/order/flashsale）
4. 执行 `loadmixed`
5. 执行 `loadsoak`
6. 导出 Grafana 截图 + 结果摘要
7. 出具压测结论（通过/不通过 + 瓶颈项 + 调优计划）
