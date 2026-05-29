import { useState } from "react";
import { adminRequest, hasAdminAuth } from "../lib/api";
import Feedback from "../components/Feedback";

type FeedbackType = "info" | "success" | "error";

type PublishProductResp = {
  productID: string;
  name: string;
  price: number;
  quantity: number;
  flashEnabled: boolean;
  activityID?: string;
  flashTitle?: string;
  flashStatus?: string;
};

const FLASH_HISTORY_KEY = "minimall_admin_flash_activity_ids";
const CURRENT_FLASH_KEY = "minimall_current_flash_activity_id";

function genProductID(): string {
  return `p_${Date.now()}`;
}

function centsToYuan(cents: number): string {
  return (cents / 100).toFixed(2);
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

  const [result, setResult] = useState<PublishProductResp | null>(null);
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
      setMessage("正在发布，请稍候...");
      const out = await adminRequest<PublishProductResp>("/admin/publish-product", {
        method: "POST",
        body: JSON.stringify({
          productID: pid || undefined,
          name: name.trim(),
          price,
          quantity,
          enableFlash,
          flashTitle,
          flashPriceCents,
          totalQuota: flashQuota,
          limitPerUser: flashLimitPerUser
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
          ? `发布成功：商品 ${out.productID} 已上架，秒杀活动 ${out.activityID} 已发布`
          : `发布成功：商品 ${out.productID} 已上架（普通售卖）`
      );
    } catch (e) {
      setMessageType("error");
      setMessage(`发布失败：${String(e)}`);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="publish-page">
      <header className="publish-hero">
        <div>
          <p className="publish-eyebrow">运营工作台</p>
          <h2>一键发布商品</h2>
          <p className="publish-subtitle">单次请求完成商品上架、库存初始化与秒杀发布</p>
        </div>
        <button className="btn-primary" disabled={busy} onClick={publishAll}>
          {busy ? "发布中..." : "立即发布"}
        </button>
      </header>

      <div className="publish-grid">
        <section className="publish-panel">
          <h3>商品信息</h3>
          <div className="field-grid">
            <label className="field">
              <span>商品 ID（可选，留空自动生成）</span>
              <div className="field-inline">
                <input value={productID} onChange={(e) => setProductID(e.target.value)} placeholder="p_keyboard_01" />
                <button type="button" className="btn-secondary" onClick={() => setProductID(genProductID())}>
                  自动生成
                </button>
              </div>
            </label>
            <label className="field">
              <span>商品名称</span>
              <input value={name} onChange={(e) => setName(e.target.value)} placeholder="机械键盘" />
            </label>
            <label className="field">
              <span>售价（分）</span>
              <input type="number" min={1} value={price} onChange={(e) => setPrice(Number(e.target.value || 0))} />
              <em>约 ¥{centsToYuan(price)}</em>
            </label>
            <label className="field">
              <span>库存数量</span>
              <input type="number" min={1} value={quantity} onChange={(e) => setQuantity(Number(e.target.value || 0))} />
            </label>
          </div>
        </section>

        <section className="publish-panel">
          <h3>秒杀配置</h3>
          <label className="switch-row">
            <input type="checkbox" checked={enableFlash} onChange={(e) => setEnableFlash(e.target.checked)} />
            <span>同时创建并发布秒杀活动</span>
          </label>
          {enableFlash ? (
            <div className="field-grid">
              <label className="field">
                <span>活动标题</span>
                <input value={flashTitle} onChange={(e) => setFlashTitle(e.target.value)} />
              </label>
              <label className="field">
                <span>秒杀价（分）</span>
                <input
                  type="number"
                  min={1}
                  value={flashPriceCents}
                  onChange={(e) => setFlashPriceCents(Number(e.target.value || 0))}
                />
                <em>约 ¥{centsToYuan(flashPriceCents)}</em>
              </label>
              <label className="field">
                <span>秒杀配额</span>
                <input type="number" min={1} value={flashQuota} onChange={(e) => setFlashQuota(Number(e.target.value || 0))} />
              </label>
              <label className="field">
                <span>单用户限购</span>
                <input
                  type="number"
                  min={1}
                  value={flashLimitPerUser}
                  onChange={(e) => setFlashLimitPerUser(Number(e.target.value || 1))}
                />
              </label>
            </div>
          ) : (
            <p className="tip">关闭后仅发布普通商品，不创建秒杀活动。</p>
          )}
        </section>
      </div>

      <Feedback message={message} type={messageType} />

      {result ? (
        <section className="publish-result">
          <h3>发布结果</h3>
          <div className="result-grid">
            <div>
              <p className="result-label">商品 ID</p>
              <p className="mono">{result.productID}</p>
            </div>
            <div>
              <p className="result-label">库存</p>
              <p>{result.quantity}</p>
            </div>
            <div>
              <p className="result-label">售价</p>
              <p>¥{centsToYuan(result.price)}</p>
            </div>
            {result.activityID ? (
              <div>
                <p className="result-label">秒杀活动 ID</p>
                <p className="mono">{result.activityID}</p>
              </div>
            ) : null}
          </div>
          {result.activityID ? <p className="tip">前台商城会自动带入该活动 ID，用户可直接参与秒杀。</p> : null}
        </section>
      ) : null}
    </div>
  );
}
