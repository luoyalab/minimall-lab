import { useState } from "react";
import { adminRequest } from "../lib/api";

export default function AdminFlashSalesPage() {
  const [title, setTitle] = useState("618 限时秒杀");
  const [productID, setProductID] = useState("");
  const [flashPriceCents, setFlashPriceCents] = useState(100);
  const [totalQuota, setTotalQuota] = useState(50);
  const [limitPerUser, setLimitPerUser] = useState(1);
  const [activityID, setActivityID] = useState("");
  const [message, setMessage] = useState("");

  const createActivity = async () => {
    setMessage("创建活动中...");
    const now = Math.floor(Date.now() / 1000);
    try {
      const out = await adminRequest<{ activityID?: string }>("/admin/flash-sales", {
        method: "POST",
        body: JSON.stringify({
          title,
          startUnix: now,
          endUnix: now + 3600,
          skus: [{ productId: productID, flashPriceCents, totalQuota, limitPerUser }]
        })
      });
      if (out.activityID) {
        setActivityID(out.activityID);
      }
      setMessage(`活动创建成功：${out.activityID || "-"}`);
    } catch (e) {
      setMessage(`创建活动失败：${String(e)}`);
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
      </div>
      <p className="tip">{message}</p>
    </div>
  );
}
