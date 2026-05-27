# API Endpoint Template

## 基本信息

- 路径：`<METHOD> /path`
- 鉴权：`Public | JWT | Admin`
- 幂等：`是/否`（若是，说明幂等键）
- 关联 RPC：`<Service>.<Method>`

## 请求

```json
{
  "field": "value"
}
```

字段说明：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `field` | `string` | 是 | 示例 |

## 响应

成功：

```json
{
  "result": "ok"
}
```

失败：

```json
{
  "error": "message"
}
```

## 状态码

- `200` 成功
- `400` 参数错误
- `401/403` 鉴权失败
- `409` 业务冲突

## 业务规则

- 规则 1
- 规则 2

## 观测与排障

- 指标：`<metric_name>`
- 日志关键字：`<keyword>`
- 追踪入口：`X-Trace-ID`
