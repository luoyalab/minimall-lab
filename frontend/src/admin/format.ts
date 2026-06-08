export function centsToYuan(cents: number): string {
  return (cents / 100).toFixed(2);
}

export function formatYuan(cents: number | undefined): string {
  if (cents == null || Number.isNaN(cents)) return "—";
  return `¥${centsToYuan(cents)}`;
}

const ORDER_STATUS: Record<string, { label: string; tone: "success" | "warning" | "neutral" | "danger" }> = {
  STOCK_LOCKED: { label: "库存锁定", tone: "neutral" },
  PAYMENT_PENDING: { label: "待支付", tone: "warning" },
  PAID: { label: "已支付", tone: "success" },
  CANCELLED: { label: "已取消", tone: "danger" }
};

const FLASH_STATUS: Record<string, { label: string; tone: "success" | "warning" | "neutral" | "danger" }> = {
  draft: { label: "草稿", tone: "neutral" },
  published: { label: "已发布", tone: "success" },
  ended: { label: "已结束", tone: "danger" }
};

export function orderStatusMeta(status?: string) {
  const key = (status || "").toUpperCase();
  return ORDER_STATUS[key] || { label: status || "未知", tone: "neutral" as const };
}

export function flashStatusMeta(status?: string) {
  const key = (status || "").toLowerCase();
  return FLASH_STATUS[key] || { label: status || "未知", tone: "neutral" as const };
}

export function genProductID(): string {
  return `p_${Date.now()}`;
}
