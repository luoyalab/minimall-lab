# 秒杀服务（flash-sale-service）

## 设计目标

- **高并发**：活动库存预热到 Redis，扣减使用 Lua 脚本原子 `DECR` + 用户限购计数。
- **高可用**：MySQL 仅存活动配置与预约审计；热路径不依赖行锁；幂等键防重复下单。
- **边界清晰**：独立 `flash_sale_db`，不直连 `product_db` / `inventory_db`。

## 流程

1. 管理端创建活动（`draft`）→ 发布 `PublishActivity` 将各 SKU 剩余量写入 Redis。
2. 用户 `TryReserve`：校验时间窗 → Redis 扣减 → 写入 `flash_reservations`（15 分钟有效）。
3. 下单前 `ValidateReservation` 或订单服务 gRPC 校验凭证。
4. `ConfirmReservation` 支付/下单成功后确认；`CancelReservation` 回滚 Redis 与 `sold_count`。

## HTTP（网关）

| 方法 | 路径 | 鉴权 |
|------|------|------|
| GET | `/flash-sales/:activityID` | 公开 |
| POST | `/flash-sales/:activityID/reserve` | JWT |
| POST | `/flash-sales/reservations/:id/confirm` | JWT |
| POST | `/flash-sales/reservations/:id/cancel` | JWT |
| POST | `/admin/flash-sales` | X-Admin-Key |
| POST | `/admin/flash-sales/:activityID/publish` | X-Admin-Key |

预约请求建议带 `Idempotency-Key` 请求头或 body `idempotencyKey`。

## Redis Key

- `flashsale:act:{activityId}:stock:{productId}` — 剩余可抢数量
- `flashsale:act:{activityId}:user:{userId}:{productId}` — 用户已抢数量
- `flashsale:idem:{idempotencyKey}` — 幂等 → reservation_id

## 与订单集成（后续）

订单创建时携带 `reservation_id`，order-service 调用 `ValidateReservation` + `ConfirmReservation`，再调 `inventory-service` 扣物理库存。
