# 最小商城 API（五阶段）

本文档描述 MiniMall 最小可用商城的后端 HTTP API 与前端页面映射，按五个阶段组织。

基础地址：`http://localhost:18000`  
用户鉴权：`Authorization: Bearer <JWT>`

---

## 阶段 1：用户登录（JWT）+ 用户表

### 数据表（`user_db`）

| 表 | 说明 |
| --- | --- |
| `users` | `user_id`, `username`(唯一), `nickname`, `password_hash` |
| `addresses` | 收货地址（可选） |

### API

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/auth/register` | 注册并返回 JWT |
| POST | `/auth/login` | 用户名密码登录 |
| POST | `/auth/token` | 开发用：仅凭 userID 换 JWT（兼容旧脚本） |
| POST | `/users` | 创建用户（无密码，兼容） |
| GET | `/users/:userID` | 查询用户 |

**注册示例**

```bash
curl -s http://localhost:18000/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"demo","password":"demo123","nickname":"演示用户"}'
```

**登录示例**

```bash
curl -s http://localhost:18000/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"demo","password":"demo123"}'
```

### 前端页面

- `/login` — 注册 / 登录

---

## 阶段 2：商品表、已发布 / 抢购列表

### 数据表（`product_db`, `flash_sale_db`）

| 表 | 说明 |
| --- | --- |
| `spus` / `skus` | 商品目录，默认 `ON_SALE` 可售 |
| `flash_activities` | 秒杀活动 |
| `flash_activity_skus` | 活动 SKU 与秒杀价 |

### API

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/storefront/home` | 首页聚合：可售商品 + 当前秒杀活动 |
| GET | `/storefront/products` | 已发布商品列表（`status=ON_SALE`） |
| GET | `/products` | 商品列表（支持 `status` 筛选） |
| GET | `/products/:productID` | 商品详情 |
| GET | `/flash-sales/:activityID` | 秒杀活动详情 |
| POST | `/admin/publish-product` | 管理端一键发布商品+库存+秒杀 |

### 前端页面

- `/` — 商城首页（普通商品 + 限时秒杀分区）
- `/products/:productID` — 商品详情

---

## 阶段 3：购物车、下单、订单查询

### 数据表

| 库 | 表 | 说明 |
| --- | --- | --- |
| `user_db` | `cart_items` | 服务端购物车 |
| `order_db` | `orders`, `order_items` | 订单主表与明细 |
| `inventory_db` | `inventory` | 库存（下单时扣减） |

### API

| 方法 | 路径 | 鉴权 | 说明 |
| --- | --- | --- | --- |
| GET | `/cart` | JWT | 查询购物车 |
| POST | `/cart/items` | JWT | 加入购物车 |
| PUT | `/cart/items/:productID` | JWT | 修改数量 |
| DELETE | `/cart/items/:productID` | JWT | 移除单品 |
| DELETE | `/cart` | JWT | 清空购物车 |
| POST | `/orders` | JWT | 创建订单（成功后自动清空购物车） |
| GET | `/orders` | JWT | 我的订单列表（分页、状态筛选） |
| GET | `/orders/:orderID` | JWT | 订单详情 |
| GET | `/inventory/:productID` | 公开 | 查询库存 |

**下单示例**

```bash
TOKEN=...
curl -s http://localhost:18000/orders \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: order-u1-001' \
  -d '{"items":[{"productID":"prd_xxx","quantity":1}]}'
```

### 前端页面

- `/cart` — 购物车与提交订单

---

## 阶段 4：个人中心、订单状态流转

### 订单状态机

```text
STOCK_LOCKED → PAYMENT_PENDING → PAID
                ↘ CANCELLED（超时未支付补偿）
```

### API

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/me/overview` | 个人概览（订单数、待支付数、最近订单） |
| GET | `/orders` | 我的订单（`?status=PAYMENT_PENDING`） |
| POST | `/payments/:orderID/pay` | 发起支付（占位） |

### 前端页面

- `/me` — 个人中心（购物车摘要、最近订单、状态流转、支付）
- `/orders` — 全部订单（状态筛选、支付轮询）

---

## 阶段 5：库存校验、防超卖、支付占位、文档

### 库存与防超卖（简化版）

| 场景 | 机制 |
| --- | --- |
| 普通下单 | `inventory-service`：`SELECT ... FOR UPDATE` + 条件扣减；Redis 分布式锁串行化 |
| 秒杀 | `flash-sale-service`：Redis Lua 原子预占 + 用户限购 |
| 下单失败 | 订单服务回滚库存；支付超时由 `compensator` 取消订单并回滚 |

### 支付占位

- `POST /payments/:orderID/pay` 立即模拟支付成功
- 发布 `PaymentSucceeded` 事件，订单状态异步更新为 `PAID`

### 相关文档

- [api-reference.md](./api-reference.md) — 完整 HTTP 参考
- [openapi.yaml](./openapi.yaml) — OpenAPI 草案
- [architecture.md](./architecture.md) — 架构说明

---

## 最短体验路径

```bash
# 1. 启动服务
go run github.com/magefile/mage up

# 2. 管理端发布商品（另开终端）
# 访问 http://localhost:5173/admin-login → 发布商品

# 3. 用户端
# 访问 http://localhost:5173/login 注册 → 首页选购 → 购物车下单 → 我的订单支付
```

前端开发：

```bash
cd frontend && npm install && npm run dev
```
