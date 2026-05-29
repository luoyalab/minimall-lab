const ORDER_STATUS_LABEL: Record<string, string> = {
  STOCK_LOCKED: "库存已锁定",
  PAYMENT_PENDING: "待支付",
  PAID: "已支付",
  CANCELLED: "已取消"
};

export function orderStatusLabel(status: string): string {
  return ORDER_STATUS_LABEL[status] || status;
}

export const ORDER_FLOW = ["STOCK_LOCKED", "PAYMENT_PENDING", "PAID"] as const;

export function orderFlowIndex(status: string): number {
  const idx = ORDER_FLOW.indexOf(status as (typeof ORDER_FLOW)[number]);
  return idx >= 0 ? idx : -1;
}
