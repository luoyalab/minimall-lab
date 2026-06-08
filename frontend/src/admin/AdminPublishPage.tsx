import { useState } from "react";
import { adminRequest, hasAdminAuth } from "../lib/api";
import AdminField from "./components/AdminField";
import AdminPageHeader from "./components/AdminPageHeader";
import AdminPanel from "./components/AdminPanel";
import { formatFlashWindow, fromDatetimeLocal, toDatetimeLocalValue } from "../lib/flashTime";
import { centsToYuan, genProductID } from "./format";

type PublishProductResp = {
  productID: string;
  name: string;
  price: number;
  quantity: number;
  flashEnabled: boolean;
  activityID?: string;
  flashStartUnix?: number;
  flashEndUnix?: number;
};

const FLASH_HISTORY_KEY = "minimall_admin_flash_activity_ids";
const CURRENT_FLASH_KEY = "minimall_current_flash_activity_id";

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
  const [flashStartLocal, setFlashStartLocal] = useState(() => toDatetimeLocalValue());
  const [flashDurationHours, setFlashDurationHours] = useState(1);
  const [result, setResult] = useState<PublishProductResp | null>(null);
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<"info" | "success" | "error">("info");
  const [busy, setBusy] = useState(false);

  const publishAll = async () => {
    if (!hasAdminAuth()) {
      setMessageType("error");
      setMessage("请先完成管理员登录");
      return;
    }
    if (!name.trim()) {
      setMessageType("error");
      setMessage("请填写商品名称");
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
    setResult(null);
    try {
      setMessageType("info");
      setMessage("正在发布...");
      const out = await adminRequest<PublishProductResp>("/admin/publish-product", {
        method: "POST",
        body: JSON.stringify({
          productID: productID.trim() || undefined,
          name: name.trim(),
          price,
          quantity,
          enableFlash,
          flashTitle,
          flashPriceCents,
          totalQuota: flashQuota,
          limitPerUser: flashLimitPerUser,
          startUnix: fromDatetimeLocal(flashStartLocal),
          durationSec: Math.max(60, flashDurationHours * 3600)
        })
      });
      setResult(out);
      if (out.activityID) {
        localStorage.setItem(CURRENT_FLASH_KEY, out.activityID);
        const history = JSON.parse(localStorage.getItem(FLASH_HISTORY_KEY) || "[]") as string[];
        localStorage.setItem(
          FLASH_HISTORY_KEY,
          JSON.stringify([out.activityID, ...history.filter((id) => id !== out.activityID)].slice(0, 20))
        );
      }
      setMessageType("success");
      setMessage(
        out.flashEnabled
          ? `已上架 ${out.productID}，秒杀 ${out.activityID}`
          : `已上架 ${out.productID}（普通售卖）`
      );
    } catch (e) {
      setMessageType("error");
      setMessage(`发布失败：${String(e)}`);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="admin-page">
      <AdminPageHeader
        eyebrow="Publish"
        title="一键发布"
        subtitle="单次请求完成商品上架、库存初始化，可选同时发布秒杀"
        actions={
          <button type="button" className="admin-btn admin-btn--primary admin-btn--ghost" disabled={busy} onClick={publishAll}>
            {busy ? "发布中..." : "立即发布"}
          </button>
        }
      />

      {message ? (
        <div className={`admin-alert admin-alert--${messageType === "error" ? "error" : messageType === "success" ? "success" : "info"}`}>
          {message}
        </div>
      ) : null}

      <div className="admin-grid-2">
        <AdminPanel title="商品信息">
          <div className="admin-grid-2">
            <label className="admin-field admin-field--wide">
              <span className="admin-field__label">商品 ID（可选）</span>
              <div className="admin-field-row">
                <input
                  className="admin-field__input"
                  value={productID}
                  onChange={(e) => setProductID(e.target.value)}
                  placeholder="留空自动生成"
                />
                <button type="button" className="admin-btn" onClick={() => setProductID(genProductID())}>
                  自动生成
                </button>
              </div>
            </label>
            <AdminField label="商品名称" value={name} onChange={(e) => setName(e.target.value)} placeholder="机械键盘" />
            <AdminField
              label="售价（分）"
              type="number"
              min={1}
              value={price}
              onChange={(e) => setPrice(Number(e.target.value || 0))}
              hint={`约 ¥${centsToYuan(price)}`}
            />
            <AdminField
              label="库存数量"
              type="number"
              min={1}
              value={quantity}
              onChange={(e) => setQuantity(Number(e.target.value || 0))}
            />
          </div>
        </AdminPanel>

        <AdminPanel title="秒杀配置" description="关闭后仅上架普通商品">
          <label className="admin-switch">
            <input type="checkbox" checked={enableFlash} onChange={(e) => setEnableFlash(e.target.checked)} />
            同时创建并发布秒杀
          </label>
          {enableFlash ? (
            <div className="admin-grid-2">
              <AdminField label="活动标题" value={flashTitle} onChange={(e) => setFlashTitle(e.target.value)} />
              <AdminField
                label="秒杀价（分）"
                type="number"
                min={1}
                value={flashPriceCents}
                onChange={(e) => setFlashPriceCents(Number(e.target.value || 0))}
                hint={`约 ¥${centsToYuan(flashPriceCents)}`}
              />
              <AdminField
                label="秒杀配额"
                type="number"
                min={1}
                value={flashQuota}
                onChange={(e) => setFlashQuota(Number(e.target.value || 0))}
              />
              <AdminField
                label="单用户限购"
                type="number"
                min={1}
                value={flashLimitPerUser}
                onChange={(e) => setFlashLimitPerUser(Number(e.target.value || 1))}
              />
              <label className="admin-field">
                <span className="admin-field__label">开始时间</span>
                <input
                  className="admin-field__input"
                  type="datetime-local"
                  value={flashStartLocal}
                  onChange={(e) => setFlashStartLocal(e.target.value)}
                />
                <span className="admin-field__hint">可预约未来场次；留空或选当前时间即立即生效</span>
              </label>
              <AdminField
                label="持续时长（小时）"
                type="number"
                min={1}
                max={168}
                value={flashDurationHours}
                onChange={(e) => setFlashDurationHours(Number(e.target.value || 1))}
                hint={`结束约 ${formatFlashWindow(fromDatetimeLocal(flashStartLocal), fromDatetimeLocal(flashStartLocal) + flashDurationHours * 3600)}`}
              />
            </div>
          ) : null}
        </AdminPanel>
      </div>

      {result ? (
        <section className="admin-result">
          <h3 style={{ margin: 0 }}>发布成功</h3>
          <div className="admin-result__grid">
            <div>
              <p className="admin-result__label">商品 ID</p>
              <p className="admin-result__value mono">{result.productID}</p>
            </div>
            <div>
              <p className="admin-result__label">库存</p>
              <p className="admin-result__value">{result.quantity}</p>
            </div>
            <div>
              <p className="admin-result__label">售价</p>
              <p className="admin-result__value">¥{centsToYuan(result.price)}</p>
            </div>
            {result.activityID ? (
              <>
                <div>
                  <p className="admin-result__label">秒杀活动</p>
                  <p className="admin-result__value mono">{result.activityID}</p>
                </div>
                {result.flashStartUnix ? (
                  <div>
                    <p className="admin-result__label">活动时间</p>
                    <p className="admin-result__value">
                      {formatFlashWindow(result.flashStartUnix, result.flashEndUnix)}
                    </p>
                  </div>
                ) : null}
              </>
            ) : null}
          </div>
        </section>
      ) : null}
    </div>
  );
}
