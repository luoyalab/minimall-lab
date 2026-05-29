import { useState } from "react";
import { adminRequest, apiRequest } from "../lib/api";

type FlashSKU = {
  productID?: string;
  flashPriceCents?: number;
  totalQuota?: number;
  remaining?: number;
  limitPerUser?: number;
};

type FlashActivity = {
  activityID?: string;
  title?: string;
  status?: string;
  skus?: FlashSKU[];
};

const HISTORY_KEY = "minimall_admin_flash_activity_ids";

export default function AdminFlashSalesPage() {
  const [title, setTitle] = useState("618 限时秒杀");
  const [productID, setProductID] = useState("");
  const [flashPriceCents, setFlashPriceCents] = useState(100);
  const [totalQuota, setTotalQuota] = useState(50);
  const [limitPerUser, setLimitPerUser] = useState(1);
  const [activityID, setActivityID] = useState("");
  const [historyIDs, setHistoryIDs] = useState<string[]>(
    JSON.parse(localStorage.getItem(HISTORY_KEY) || "[]") as string[]
  );
  const [detail, setDetail] = useState<FlashActivity | null>(null);
  const [message, setMessage] = useState("");

  const createActivity = async () => {
    setMessage("创建活动中...");
    const now = Math.floor(Date.now() / 1000);
    try {
      const out = await adminRequest<{ activityID?: string; activity_id?: string }>("/admin/flash-sales", {
        method: "POST",
        body: JSON.stringify({
          title,
          startUnix: now,
          endUnix: now + 3600,
          skus: [{ productId: productID, flashPriceCents, totalQuota, limitPerUser }]
        })
      });
      const id = out.activityID || out.activity_id;
      if (id) {
        setActivityID(id);
        const next = [id, ...historyIDs.filter((hid) => hid !== id)].slice(0, 20);
        setHistoryIDs(next);
        localStorage.setItem(HISTORY_KEY, JSON.stringify(next));
      }
      setMessage(`活动创建成功：${id || "-"}`);
    } catch (e) {
      setMessage(`创建活动失败：${String(e)}`);
    }
  };

  const queryDetail = async (id?: string) => {
    const queryID = id || activityID;
    if (!queryID) {
      setMessage("请先输入活动 ID");
      return;
    }
    setMessage("查询活动状态中...");
    try {
      const out = await apiRequest<FlashActivity>(`/flash-sales/${queryID}`);
      setDetail(out);
      setMessage(`查询成功：${queryID}`);
    } catch (e) {
      setMessage(`查询失败：${String(e)}`);
    }
  };

  const publish = async () => {
    if (!activityID) {
      setMessage("请先输入活动 ID");
      return;
    }
    setMessage("发布中...");
    try {
      await adminRequest(`/admin/flash-sales/${activityID}/publish`, { method: "POST" });
      setMessage(`活动已发布：${activityID}`);
    } catch (e) {
      setMessage(`发布失败：${String(e)}`);
    }
  };

  return (
    <div className="card">
      <h2>秒杀活动管理</h2>
      <label>
        标题
        <input value={title} onChange={(e) => setTitle(e.target.value)} />
      </label>
      <label>
        商品 ID
        <input value={productID} onChange={(e) => setProductID(e.target.value)} />
      </label>
      <label>
        秒杀价（分）
        <input type="number" value={flashPriceCents} onChange={(e) => setFlashPriceCents(Number(e.target.value || 0))} />
      </label>
      <label>
        配额
        <input type="number" value={totalQuota} onChange={(e) => setTotalQuota(Number(e.target.value || 0))} />
      </label>
      <label>
        单用户限购
        <input type="number" value={limitPerUser} onChange={(e) => setLimitPerUser(Number(e.target.value || 1))} />
      </label>
      <label>
        活动 ID（用于发布）
        <input value={activityID} onChange={(e) => setActivityID(e.target.value)} />
      </label>
      <div className="actions">
        <button onClick={createActivity}>创建活动</button>
        <button onClick={publish}>发布活动</button>
        <button onClick={() => queryDetail()}>查询活动状态</button>
      </div>
      <p className="tip">{message}</p>
      <div className="card">
        <h3>活动历史（本地）</h3>
        <div className="actions">
          {historyIDs.map((id) => (
            <button key={id} onClick={() => queryDetail(id)}>
              {id}
            </button>
          ))}
        </div>
      </div>
      {detail ? (
        <div className="card">
          <h3>活动详情</h3>
          <p>ID: {detail.activityID || "-"}</p>
          <p>标题: {detail.title || "-"}</p>
          <p>状态: {detail.status || "-"}</p>
          <div className="table-wrap">
            <table className="table">
              <thead>
                <tr>
                  <th>Product ID</th>
                  <th>Flash Price</th>
                  <th>Total Quota</th>
                  <th>Remaining</th>
                  <th>Limit/User</th>
                </tr>
              </thead>
              <tbody>
                {(detail.skus || []).map((sku, idx) => (
                  <tr key={`${sku.productID || "sku"}-${idx}`}>
                    <td className="mono">{sku.productID || "-"}</td>
                    <td>{sku.flashPriceCents ?? "-"}</td>
                    <td>{sku.totalQuota ?? "-"}</td>
                    <td>{sku.remaining ?? "-"}</td>
                    <td>{sku.limitPerUser ?? "-"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      ) : null}
    </div>
  );
}
