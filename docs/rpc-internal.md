# RPC 内部文档（gRPC）

本文档描述服务间 gRPC 契约、调用边界和演进约束。所有 proto 定义位于 `protocol/proto/`，生成代码位于 `protocol/gen/go/pb/`。

## 1. 总体规则

- 仅通过 gRPC 调用跨服务能力，禁止跨库 SQL。
- 服务发现通过 etcd，客户端由 `internal/kit/rpc_pool.go` 统一管理。
- 读写边界遵循 Database-per-service。
- 关键写请求必须具备幂等策略（业务键或请求键）。

## 2. 服务契约总览

| 服务 | proto 文件 | 核心 RPC |
| --- | --- | --- |
| UserService | `protocol/proto/user/user.proto` | `CreateUser` `GetUser` `ListUserAddresses` `CreateUserAddress` `DeleteUserAddress` `SetDefaultAddress` |
| ProductService | `protocol/proto/product/product.proto` | `CreateProduct` `GetProduct` `ListProducts` `CreateCategory` `CreateBrand` `CreateSpu` `CreateSku` |
| InventoryService | `protocol/proto/inventory/inventory.proto` | `SetStock` `GetStock` `DeductStock` `RollbackStock` |
| OrderService | `protocol/proto/order/order.proto` | `CreateOrder` `GetOrder` |
| PaymentService | `protocol/proto/payment/payment.proto` | `CreatePayment` `PayOrder` `GetPayment` |
| FlashSaleService | `protocol/proto/flashsale/flashsale.proto` | `TryReserve` `ValidateReservation` `ConfirmReservation` `CancelReservation` |
| RatingService | `protocol/proto/rating/rating.proto` | `CreateRating` `ListProductRatings` `CreateRatingReply` |
| AnalyticsService | `protocol/proto/analytics/analytics.proto` | `Overview` `ListOrders` `DailyStats` `ProductSales` `CDCStatus` |

## 3. 关键调用链（订单）

### 下单（同步）

1. `OrderService.CreateOrder`
2. 调 `UserService.GetUser` 校验用户
3. 调 `ProductService.GetProduct` 获取价格
4. 调 `InventoryService.DeductStock` 扣库存
5. 调 `PaymentService.CreatePayment` 创建支付单

### 支付成功（异步）

1. `PaymentService.PayOrder` 发布 `PaymentSucceeded`
2. `OrderService` 订阅事件，状态流转 `PAYMENT_PENDING -> PAID`
3. 若为秒杀单，调用 `FlashSaleService.ConfirmReservation`
4. `AnalyticsService` 投影读模型

## 4. 状态与错误约定

- 订单状态：`STOCK_LOCKED` `PAYMENT_PENDING` `PAID` `CANCELLED`
- 秒杀预约状态：`reserved` `confirmed` `cancelled` `expired`
- 公共错误码在 `internal/kit/errors/codes.go` 维护。

## 5. 变更流程（RPC）

1. 修改 `.proto`
2. 运行 `go run github.com/magefile/mage proto`
3. 更新服务实现与调用方
4. 更新 `docs/rpc-internal.md` 与 `docs/api-reference.md`
5. 增加或更新测试

## 6. 设计建议

- 请求中避免透传前端可篡改金额；金额以服务端权威源（商品/预约）为准。
- 对并发写路径优先考虑“状态机 + 幂等键 + 补偿任务”。
- 事件消费者失败要可重试（JetStream nack/retry），避免 silent drop。
