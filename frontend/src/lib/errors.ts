/** Map API error text to user-friendly Chinese messages. */
export function friendlyAPIError(raw: string): string {
  const lower = raw.toLowerCase();
  if (lower.includes("60002") || lower.includes("per-user limit")) {
    return "您已达到该商品秒杀限购次数。若已抢购成功，请前往购物车提交订单。";
  }
  if (lower.includes("60001") || lower.includes("sold out")) {
    return "秒杀库存已抢完，请稍后再试或选购其他商品。";
  }
  if (lower.includes("60003") || lower.includes("not active")) {
    return "秒杀活动未开始或已结束。";
  }
  if (lower.includes("invalid token") || lower.includes("missing bearer")) {
    return "登录已失效，请重新登录。";
  }
  if (lower.includes("90005") || lower.includes("invalid username")) {
    return "用户名或密码错误。";
  }
  if (lower.includes("context deadline exceeded") || lower.includes("timeout")) {
    return "服务响应超时，请稍后重试。";
  }
  const m = raw.match(/\[(\d+)\]\s*([^:]+)/);
  if (m) {
    return m[2].trim();
  }
  return raw.replace(/^Error:\s*/i, "").slice(0, 200);
}
