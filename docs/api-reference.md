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

### 2.2 用户签发 JWT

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

## 5. 库存

- `POST /inventory`
- `GET /inventory/:productID`

## 6. 订单与支付

### 6.1 创建订单

`POST /orders`（JWT）

```json
{
  "userID": "u1",
  "reservationID": "fsr_xxx",
  "items": [{"productID": "p1", "quantity": 1}]
}
```

说明：

- 普通单：`reservationID` 可空。
- 秒杀单：`reservationID` 必填，且 `items` 必须与预约一致。

### 6.2 查询订单

- `GET /orders/:orderID`（JWT）

### 6.3 支付

- `POST /payments/:orderID/pay`（JWT）
- `GET /payments/:paymentID`（JWT）

## 7. 秒杀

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

## 8. 运营查询（Admin）

- `GET /admin/overview`
- `GET /admin/orders`
- `GET /admin/stats/daily`
- `GET /admin/products/sales`
- `GET /admin/cdc/status`

## 9. 状态码建议

- `200`：成功
- `400`：请求参数非法
- `401`：缺失或无效 JWT
- `403`：用户身份不匹配 / 管理权限不足
- `404`：资源不存在
- `409`：冲突（库存不足、秒杀已售罄等）
- `502`：网关下游服务不可用

## 10. 联调顺序建议

1. `POST /auth/token`
2. 创建用户/商品/库存
3. 创建订单
4. 支付订单
5. 查询 admin 报表确认读侧投影
