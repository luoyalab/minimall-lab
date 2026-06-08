# API 接口文档（HTTP）

网关地址：`http://localhost:18000`

机器可消费规范：`docs/openapi.yaml`（OpenAPI 3.1 草案，可导入 Swagger UI / Postman）。

## 1. 通用约定

- `Content-Type: application/json`
- JWT：`Authorization: Bearer <token>`
- 管理端（推荐）：`POST /admin/auth/login` 获取管理员 JWT，后续请求带 `Authorization: Bearer <admin-token>`
- 管理端（兼容）：`X-Admin-Key: minimall-admin-key`
- 响应错误统一结构：`{"error":"..."}`

## 2. 认证

### 2.1 管理员登录

`POST /admin/auth/login`

```json
{"username":"admin","password":"minimall-admin"}
```

响应：

```json
{"token":"<admin-jwt>","username":"admin"}
```

### 2.2 用户注册

`POST /auth/register`

```json
{"username":"demo","password":"demo123","nickname":"演示用户"}
```

### 2.3 用户登录

`POST /auth/login`

```json
{"username":"demo","password":"demo123"}
```

### 2.4 用户签发 JWT（开发）

`POST /auth/token`

```json
{"userID":"u1"}
```

响应：

```json
{"token":"<jwt>","userID":"u1"}
```

## 3. 用户

- `POST /users`
- `GET /users/:userID`
- `GET /users/:userID/addresses`（JWT）
- `POST /users/:userID/addresses`（JWT）
- `DELETE /users/:userID/addresses/:addressID`（JWT）
- `POST /users/:userID/addresses/:addressID/default`（JWT）

## 4. 商品目录

- 分类：`POST /categories` `GET /categories`
- 品牌：`POST /brands` `GET /brands`
- SPU：`POST /spus` `GET /spus` `GET /spus/:spuID`
- SKU：`POST /skus` `GET /skus/:skuID` `PATCH /skus/:skuID/status`
- 兼容商品接口：`POST /products` `GET /products` `GET /products/:productID`
- 商城聚合：`GET /storefront/home` `GET /storefront/products`
- 管理端一键发布：`POST /admin/publish-product`

## 5. 购物车

- `GET /cart`（JWT）
- `POST /cart/items`（JWT，服务端校验商品价格）
- `PUT /cart/items/:productID`（JWT）
- `DELETE /cart/items/:productID`（JWT）
- `DELETE /cart`（JWT）

## 6. 订单与支付

### 6.1 创建订单

`POST /orders`（JWT）

```json
{
  "userID": "u1",
  "reservationID": "fsr_xxx",
  "idempotencyKey": "order-u1-001",
  "items": [{"productID": "p1", "quantity": 1}]
}
```

说明：

- 普通单：`reservationID` 可空。
- 秒杀单：`reservationID` 必填，且 `items` 必须与预约一致。
- `orderID/order_id` 不允许由客户端传入；订单号由 order-service 服务端生成。
- `idempotencyKey` 必填，也可用请求头 `Idempotency-Key` 传入；重复提交返回已有订单，不会重复扣库存或创建支付。

### 6.2 查询订单

- `GET /orders`（JWT，我的订单列表，读模型为空时回退 order-service）
- `GET /orders/:orderID`（JWT，仅可查询本人订单）

### 6.3 个人中心

- `GET /me/overview`（JWT）

### 6.4 支付

- `POST /payments/:orderID/pay`（JWT，可带 `Idempotency-Key` 请求头；同一订单已支付时直接返回已有支付记录）
- `GET /payments/:paymentID`（JWT）

## 7. 库存

- `POST /inventory`
- `GET /inventory/:productID`

## 8. 秒杀

### 用户侧

- `GET /flash-sales/:activityID`
- `POST /flash-sales/:activityID/reserve`（JWT）
- `POST /flash-sales/reservations/:reservationID/confirm`（JWT）
- `POST /flash-sales/reservations/:reservationID/cancel`（JWT）

预约请求示例：

```json
{
  "productId": "p1",
  "quantity": 1,
  "idempotencyKey": "reserve-u1-p1-001"
}
```

### 管理侧

- `POST /admin/flash-sales`
- `POST /admin/flash-sales/:activityID/publish`

## 9. 运营查询（Admin）

- `GET /admin/overview`
- `GET /admin/orders`
- `GET /admin/stats/daily`
- `GET /admin/products/sales`
- `GET /admin/cdc/status`

## 10. 状态码建议

- `200`：成功
- `400`：请求参数非法
- `401`：缺失或无效 JWT
- `403`：用户身份不匹配 / 管理权限不足
- `404`：资源不存在
- `409`：冲突（库存不足、秒杀已售罄等）
- `502`：网关下游服务不可用

## 11. 联调顺序建议

1. `POST /auth/register` 或 `POST /auth/login`
2. `GET /storefront/home` 浏览商品
3. `POST /cart/items` 加购 → `POST /orders` 下单
4. `GET /orders` / `GET /me/overview` 查看订单
5. `POST /payments/:orderID/pay` 支付
