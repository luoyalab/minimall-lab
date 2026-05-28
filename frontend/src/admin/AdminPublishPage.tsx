import { useState } from "react";
import { adminRequest, hasAdminAuth } from "../lib/api";
import Feedback from "../components/Feedback";

type FeedbackType = "info" | "success" | "error";

const FLASH_HISTORY_KEY = "minimall_admin_flash_activity_ids";
const CURRENT_FLASH_KEY = "minimall_current_flash_activity_id";

function genProductID(): string {
  return `p_${Date.now()}`;
}

export default function AdminPublishPage() {
  const [productID, setProductID] = useState("");
  const [name, setName] = useState("");
  const [price, setPrice] = useState(19900);
  const [quantity, setQuantity] = useState(100);

  const [enableFlash, setEnableFlash] = useState(true);
  const [flashTitle, setFlashTitle] = useState("限时秒杀");
  const [flashPriceCents, setFlashPriceCents] = useState(9900);
  const [flashQuota, setFlashQuota] = useState(50);
  const [flashLimitPerUser, setFlashLimitPerUser] = useState(1);

  const [lastActivityID, setLastActivityID] = useState(
    localStorage.getItem(CURRENT_FLASH_KEY) || ""
  );
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<FeedbackType>("info");
  const [busy, setBusy] = useState(false);

  const publishAll = async () => {
    if (!hasAdminAuth()) {
      setMessageType("error");
      setMessage("请先在 /admin-login 完成管理员登录");
      return;
    }
    const pid = productID.trim();
    if (!pid || !name.trim()) {
      setMessageType("error");
      setMessage("请填写商品 ID 与名称");
      return;
    }
    if (price <= 0 || quantity <= 0) {
      setMessageType("error");
      setMessage("售价与库存必须大于 0");
      return;
    }
    if (enableFlash && (flashPriceCents <= 0 || flashQuota <= 0)) {
      setMessageType("error");
      setMessage("秒杀价与配额必须大于 0");
      return;
    }

    setBusy(true);
    try {
      setMessageType("info");
      setMessage("步骤 1/3：创建商品...");
      await adminRequest("/products", {
        method: "POST",
        body: JSON.stringify({ productID: pid, name: name.trim(), price })
      });

      setMessage("步骤 2/3：设置库存...");
      await adminRequest("/inventory", {
        method: "POST",
        body: JSON.stringify({ productID: pid, quantity })
      });

      if (!enableFlash) {
        setMessageType("success");
        setMessage(`发布完成：商品 ${pid} 已上架（普通售卖）`);
        return;
      }

      setMessage("步骤 3/4：创建秒杀活动...");
      const now = Math.floor(Date.now() / 1000);
      const created = await adminRequest<{ activityID?: string }>("/admin/flash-sales", {
        method: "POST",
        body: JSON.stringify({
          title: flashTitle,
          startUnix: now,
          endUnix: now + 3600,
          skus: [
            {
              productId: pid,
              flashPriceCents,
              totalQuota: flashQuota,
              limitPerUser: flashLimitPerUser
            }
          ]
        })
      });
      const activityID = created.activityID;
      if (!activityID) {
        throw new Error("秒杀活动创建成功但未返回 activityID");
      }

      setMessage("步骤 4/4：发布秒杀活动...");
      await adminRequest(`/admin/flash-sales/${activityID}/publish`, { method: "POST" });

      localStorage.setItem(CURRENT_FLASH_KEY, activityID);
      const history = JSON.parse(localStorage.getItem(FLASH_HISTORY_KEY) || "[]") as string[];
      localStorage.setItem(
        FLASH_HISTORY_KEY,
        JSON.stringify([activityID, ...history.filter((id) => id !== activityID)].slice(0, 20))
      );
      setLastActivityID(activityID);

      setMessageType("success");
      setMessage(
        `一键发布完成：商品 ${pid}，库存 ${quantity}，秒杀活动 ${activityID} 已发布。前台商城可输入该活动 ID 参与秒杀。`
      );
    } catch (e) {
      setMessageType("error");
      setMessage(`发布失败：${String(e)}`);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="card">
      <h2>发布商品（一步完成）</h2>
      <p className="tip">依次执行：创建商品 → 设置库存 →（可选）创建并发布秒杀活动</p>

      <div className="form-section">
        <h3>商品信息</h3>
        <label>
          商品 ID
          <div className="actions">
            <input value={productID} onChange={(e) => setProductID(e.target.value)} placeholder="例如 p_keyboard_01" />
            <button type="button" onClick={() => setProductID(genProductID())}>
              自动生成
            </button>
          </div>
        </label>
        <label>
          商品名称
          <input value={name} onChange={(e) => setName(e.target.value)} placeholder="例如 机械键盘" />
        </label>
        <label>
          售价（分）
          <input type="number" min={1} value={price} onChange={(e) => setPrice(Number(e.target.value || 0))} />
        </label>
        <label>
          库存数量
          <input type="number" min={1} value={quantity} onChange={(e) => setQuantity(Number(e.target.value || 0))} />
        </label>
      </div>

      <div className="form-section">
        <h3>秒杀配置</h3>
        <label className="checkbox-row">
          <input type="checkbox" checked={enableFlash} onChange={(e) => setEnableFlash(e.target.checked)} />
          同时创建并发布秒杀活动
        </label>
        {enableFlash ? (
          <>
            <label>
              活动标题
              <input value={flashTitle} onChange={(e) => setFlashTitle(e.target.value)} />
            </label>
            <label>
              秒杀价（分）
              <input
                type="number"
                min={1}
                value={flashPriceCents}
                onChange={(e) => setFlashPriceCents(Number(e.target.value || 0))}
              />
            </label>
            <label>
              秒杀配额
              <input type="number" min={1} value={flashQuota} onChange={(e) => setFlashQuota(Number(e.target.value || 0))} />
            </label>
            <label>
              单用户限购
              <input
                type="number"
                min={1}
                value={flashLimitPerUser}
                onChange={(e) => setFlashLimitPerUser(Number(e.target.value || 1))}
              />
            </label>
          </>
        ) : null}
      </div>

      <div className="actions">
        <button disabled={busy} onClick={publishAll}>
          {busy ? "发布中..." : "一键发布"}
        </button>
      </div>

      <Feedback message={message} type={messageType} />

      {lastActivityID ? (
        <div className="card highlight">
          <p>
            当前秒杀活动 ID：<span className="mono">{lastActivityID}</span>
          </p>
          <p className="tip">用户可在商城首页输入该 ID 参与秒杀。</p>
        </div>
      ) : null}
    </div>
  );
}
