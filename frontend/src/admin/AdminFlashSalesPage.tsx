import { useState } from "react";
import { Link } from "react-router-dom";
import { adminRequest, apiRequest } from "../lib/api";
import AdminDataTable from "./components/AdminDataTable";
import AdminField from "./components/AdminField";
import AdminPageHeader from "./components/AdminPageHeader";
import AdminPanel from "./components/AdminPanel";
import AdminStatusBadge from "./components/AdminStatusBadge";
import { formatFlashWindow, fromDatetimeLocal, pickUnix, toDatetimeLocalValue } from "../lib/flashTime";
import { flashStatusMeta, formatYuan } from "./format";

type FlashSKU = {
  productID?: string;
  productId?: string;
  flashPriceCents?: number;
  totalQuota?: number;
  remaining?: number;
  limitPerUser?: number;
};

type FlashActivity = {
  activityID?: string;
  activity_id?: string;
  title?: string;
  status?: string;
  startUnix?: number;
  endUnix?: number;
  start_unix?: number;
  end_unix?: number;
  skus?: FlashSKU[];
};

const HISTORY_KEY = "minimall_admin_flash_activity_ids";

export default function AdminFlashSalesPage() {
  const [title, setTitle] = useState("618 限时秒杀");
  const [productID, setProductID] = useState("");
  const [flashPriceCents, setFlashPriceCents] = useState(9900);
  const [totalQuota, setTotalQuota] = useState(50);
  const [limitPerUser, setLimitPerUser] = useState(1);
  const [startLocal, setStartLocal] = useState(() => toDatetimeLocalValue());
  const [endLocal, setEndLocal] = useState(() => toDatetimeLocalValue(Math.floor(Date.now() / 1000) + 3600));
  const [activityID, setActivityID] = useState("");
  const [historyIDs, setHistoryIDs] = useState<string[]>(
    JSON.parse(localStorage.getItem(HISTORY_KEY) || "[]") as string[]
  );
  const [detail, setDetail] = useState<FlashActivity | null>(null);
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<"info" | "success" | "error">("info");
  const [busy, setBusy] = useState(false);

  const createActivity = async () => {
    if (!productID.trim()) {
      setMessageType("error");
      setMessage("请填写商品 ID（可先在一键发布中获取）");
      return;
    }
    const startUnix = fromDatetimeLocal(startLocal);
    const endUnix = fromDatetimeLocal(endLocal);
    if (endUnix <= startUnix) {
      setMessageType("error");
      setMessage("结束时间必须晚于开始时间");
      return;
    }
    setBusy(true);
    try {
      const out = await adminRequest<{ activityID?: string; activity_id?: string }>("/admin/flash-sales", {
        method: "POST",
        body: JSON.stringify({
          title,
          startUnix,
          endUnix,
          skus: [{ productId: productID.trim(), flashPriceCents, totalQuota, limitPerUser }]
        })
      });
      const id = out.activityID || out.activity_id;
      if (id) {
        setActivityID(id);
        const next = [id, ...historyIDs.filter((hid) => hid !== id)].slice(0, 20);
        setHistoryIDs(next);
        localStorage.setItem(HISTORY_KEY, JSON.stringify(next));
      }
      setMessageType("success");
      setMessage(`活动已创建：${id || "—"}，请继续「发布活动」`);
    } catch (e) {
      setMessageType("error");
      setMessage(`创建失败：${String(e)}`);
    } finally {
      setBusy(false);
    }
  };

  const queryDetail = async (id?: string) => {
    const queryID = id || activityID;
    if (!queryID) {
      setMessageType("error");
      setMessage("请输入活动 ID");
      return;
    }
    setActivityID(queryID);
    try {
      const out = await apiRequest<FlashActivity>(`/flash-sales/${queryID}`);
      setDetail(out);
      setMessageType("success");
      setMessage(`已加载活动 ${queryID}`);
    } catch (e) {
      setMessageType("error");
      setMessage(`查询失败：${String(e)}`);
    }
  };

  const publish = async () => {
    if (!activityID) {
      setMessageType("error");
      setMessage("请先输入活动 ID");
      return;
    }
    setBusy(true);
    try {
      await adminRequest(`/admin/flash-sales/${activityID}/publish`, { method: "POST" });
      setMessageType("success");
      setMessage(`活动已发布：${activityID}`);
      await queryDetail(activityID);
    } catch (e) {
      setMessageType("error");
      setMessage(`发布失败：${String(e)}`);
    } finally {
      setBusy(false);
    }
  };

  const skus = detail?.skus || [];
  const actId = detail?.activityID || detail?.activity_id;
  const statusMeta = flashStatusMeta(detail?.status);
  const detailStart = pickUnix(detail?.startUnix, detail?.start_unix);
  const detailEnd = pickUnix(detail?.endUnix, detail?.end_unix);

  return (
    <div className="admin-page">
      <AdminPageHeader
        eyebrow="Flash Sale"
        title="秒杀活动"
        subtitle="创建草稿 → 发布到 Redis 热路径；也可在「发布商品」中一并完成"
        actions={
          <Link to="/admin/publish" className="admin-btn admin-btn--ghost">
            一键发布商品
          </Link>
        }
      />

      {message ? (
        <div className={`admin-alert admin-alert--${messageType === "error" ? "error" : messageType === "success" ? "success" : "info"}`}>
          {message}
        </div>
      ) : null}

      <div className="admin-grid-2">
        <AdminPanel title="新建活动">
          <div className="admin-grid-2">
            <AdminField label="活动标题" value={title} onChange={(e) => setTitle(e.target.value)} />
            <AdminField label="商品 ID" value={productID} onChange={(e) => setProductID(e.target.value)} placeholder="来自发布结果" />
            <AdminField
              label="秒杀价（分）"
              type="number"
              value={flashPriceCents}
              onChange={(e) => setFlashPriceCents(Number(e.target.value || 0))}
              hint={formatYuan(flashPriceCents)}
            />
            <AdminField label="配额" type="number" value={totalQuota} onChange={(e) => setTotalQuota(Number(e.target.value || 0))} />
            <AdminField label="单用户限购" type="number" value={limitPerUser} onChange={(e) => setLimitPerUser(Number(e.target.value || 1))} />
            <label className="admin-field">
              <span className="admin-field__label">开始时间</span>
              <input
                className="admin-field__input"
                type="datetime-local"
                value={startLocal}
                onChange={(e) => setStartLocal(e.target.value)}
              />
            </label>
            <label className="admin-field">
              <span className="admin-field__label">结束时间</span>
              <input
                className="admin-field__input"
                type="datetime-local"
                value={endLocal}
                onChange={(e) => setEndLocal(e.target.value)}
              />
            </label>
          </div>
          <div className="admin-actions">
            <button type="button" className="admin-btn admin-btn--primary" disabled={busy} onClick={createActivity}>
              创建活动
            </button>
          </div>
        </AdminPanel>

        <AdminPanel title="发布 / 查询">
          <AdminField label="活动 ID" value={activityID} onChange={(e) => setActivityID(e.target.value)} placeholder="创建后自动填入" wide />
          <div className="admin-actions">
            <button type="button" className="admin-btn admin-btn--primary" disabled={busy} onClick={publish}>
              发布活动
            </button>
            <button type="button" className="admin-btn" disabled={busy} onClick={() => queryDetail()}>
              查询状态
            </button>
          </div>
          {historyIDs.length > 0 ? (
            <div>
              <p className="admin-field__label">最近活动（本地记录）</p>
              <div className="admin-chip-list">
                {historyIDs.map((id) => (
                  <button
                    key={id}
                    type="button"
                    className={`admin-chip${activityID === id ? " active" : ""}`}
                    onClick={() => queryDetail(id)}
                    title={id}
                  >
                    {id.slice(0, 16)}…
                  </button>
                ))}
              </div>
            </div>
          ) : null}
        </AdminPanel>
      </div>

      {detail ? (
        <AdminPanel
          title={detail.title || "活动详情"}
          description={
            <span style={{ display: "flex", flexDirection: "column", gap: 6 }}>
              <span style={{ display: "inline-flex", gap: 8, alignItems: "center", flexWrap: "wrap" }}>
                <span className="mono">{actId}</span>
                <AdminStatusBadge label={statusMeta.label} tone={statusMeta.tone} />
              </span>
              <span className="admin-field__hint">{formatFlashWindow(detailStart, detailEnd)}</span>
            </span>
          }
        >
          <AdminDataTable
            rows={skus}
            rowKey={(s, i) => s.productID || s.productId || `sku-${i}`}
            emptyTitle="无 SKU"
            columns={[
              {
                key: "pid",
                header: "商品",
                className: "mono",
                render: (s) => s.productID || s.productId || "—"
              },
              { key: "price", header: "秒杀价", render: (s) => formatYuan(s.flashPriceCents) },
              { key: "quota", header: "配额", render: (s) => s.totalQuota ?? "—" },
              { key: "remain", header: "剩余", render: (s) => s.remaining ?? "—" },
              { key: "limit", header: "限购", render: (s) => s.limitPerUser ?? "—" }
            ]}
          />
        </AdminPanel>
      ) : null}
    </div>
  );
}
