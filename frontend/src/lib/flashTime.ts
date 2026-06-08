export type FlashPhase = "pending" | "active" | "ended";

export function pickUnix(...values: Array<number | undefined>): number | undefined {
  for (const v of values) {
    if (v != null && v > 0) return v;
  }
  return undefined;
}

export function flashPhase(startUnix?: number, endUnix?: number, nowSec = Math.floor(Date.now() / 1000)): FlashPhase {
  if (startUnix && nowSec < startUnix) return "pending";
  if (endUnix && nowSec > endUnix) return "ended";
  return "active";
}

export function formatUnixLocal(sec?: number): string {
  if (!sec) return "—";
  return new Date(sec * 1000).toLocaleString();
}

export function formatFlashWindow(startUnix?: number, endUnix?: number): string {
  if (!startUnix && !endUnix) return "时间未设置";
  return `${formatUnixLocal(startUnix)} — ${formatUnixLocal(endUnix)}`;
}

export function flashPhaseLabel(phase: FlashPhase): string {
  switch (phase) {
    case "pending":
      return "未开始";
    case "active":
      return "进行中";
    case "ended":
      return "已结束";
  }
}

/** Value for `<input type="datetime-local" />`. */
export function toDatetimeLocalValue(sec?: number): string {
  const d = sec ? new Date(sec * 1000) : new Date();
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function fromDatetimeLocal(value: string): number {
  return Math.floor(new Date(value).getTime() / 1000);
}

export function formatCountdown(sec: number): string {
  if (sec <= 0) return "即将开始";
  const h = Math.floor(sec / 3600);
  const m = Math.floor((sec % 3600) / 60);
  const s = sec % 60;
  if (h > 0) return `${h}小时${m}分`;
  if (m > 0) return `${m}分${s}秒`;
  return `${s}秒`;
}
