# 前端架构方案（商城前台 + 后台）

## 技术选型

- 框架：React 18 + TypeScript
- 构建：Vite 5
- 路由：React Router
- 请求：Fetch（封装在 `src/lib/api.ts`）
- 样式：原生 CSS + 组件级样式约定

## 目录结构

```text
frontend/
  src/
    admin/            # 后台页面
    storefront/       # 商城前台页面
    components/       # 通用组件（布局、表单、卡片等）
    lib/              # API 客户端、鉴权、工具函数
    App.tsx
    main.tsx
    styles.css
```

## 路由规划

- 前台：
  - `/` 商品列表
  - `/products/:id` 商品详情
  - `/orders` 我的订单
  - `/login` 登录获取 JWT
- 后台：
  - `/admin` 运营概览
  - `/admin/products` 商品管理
  - `/admin/orders` 订单查询
  - `/admin/flash-sales` 秒杀管理

## 鉴权策略

- 用户登录调用 `POST /auth/token`，存储 JWT 到 `localStorage`。
- 前台需鉴权接口自动携带 `Authorization: Bearer <token>`。
- 后台接口使用 `X-Admin-Key`（默认读取 `localStorage` 或 fallback `minimall-admin-key`）。

## 开发规范

- 页面按业务拆分，避免单文件堆积。
- API 类型定义尽量与 `docs/openapi.yaml` 对齐。
- 每个新增业务页面至少包含：
  - 加载态
  - 错误态
  - 空数据态
