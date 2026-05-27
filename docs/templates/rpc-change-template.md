# RPC Change Template

## 变更摘要

- 服务：`<Service>`
- proto 文件：`protocol/proto/<domain>/<file>.proto`
- 变更类型：`新增方法 | 字段扩展 | 语义调整 | 废弃`

## 契约变更

### 请求

- 新增字段：`field_name`（类型、默认值、兼容策略）

### 响应

- 新增字段：`field_name`（类型、默认值、兼容策略）

### 方法

- `rpc Method(Request) returns (Response)`

## 向后兼容

- 是否兼容旧客户端：`是/否`
- 若否，迁移策略：
  1. ...
  2. ...

## 调用链影响

- 调用方服务：
- 事件链路影响：
- 数据库影响：

## 验证

- [ ] `mage proto`
- [ ] 单元测试
- [ ] 集成/冒烟验证
- [ ] 文档同步更新（API / RPC / 架构）
