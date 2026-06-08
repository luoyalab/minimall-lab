import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { apiRequest, authedRequest, hasUserToken } from "../lib/api";
import { friendlyAPIError } from "../lib/errors";
import {
  flashPhase,
  flashPhaseLabel,
  formatCountdown,
  formatFlashWindow,
  pickUnix
} from "../lib/flashTime";
import type { ListProductsResponse, Product } from "./types";
import { addToCart, setCartItems } from "./cart";

type ReservationResp = {
  reservationID?: string;
  reservationId?: string;
  reservation?: { reservationID?: string; reservationId?: string };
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
  skus?: Array<{ productId?: string; productID?: string; flashPriceCents?: number; remaining?: number }>;
};
type StorefrontHomeResp = {
  products?: Product[];
  flashActivity?: FlashActivity;
  flashActivityID?: string;
};

export default function HomePage() {
  const navigate = useNavigate();
  const [products, setProducts] = useState<Product[]>([]);
  const [keyword, setKeyword] = useState("");
  const [activityID, setActivityID] = useState("");
  const [flashActivity, setFlashActivity] = useState<FlashActivity | null>(null);
  const [message, setMessage] = useState("");
  const [nowTick, setNowTick] = useState(Math.floor(Date.now() / 1000));

  const flashStart = pickUnix(flashActivity?.startUnix, flashActivity?.start_unix);
  const flashEnd = pickUnix(flashActivity?.endUnix, flashActivity?.end_unix);
  const flashPhaseState = flashPhase(flashStart, flashEnd, nowTick);

  useEffect(() => {
    const t = window.setInterval(() => setNowTick(Math.floor(Date.now() / 1000)), 1000);
    return () => window.clearInterval(t);
  }, []);

  useEffect(() => {
    const loadLegacyProducts = async () => {
      const legacy = await apiRequest<ListProductsResponse>("/products?page=1&pageSize=20");
      const list = legacy.items || (legacy as unknown as { products?: Product[] }).products || [];
      setProducts(list);
      setFlashActivity(null);
      setActivityID("");
      setMessage("网关未升级到新版首页接口，已自动切换兼容模式。");
    };

    apiRequest<StorefrontHomeResp>("/storefront/home")
      .then((out) => {
        const list = out.products || (out as unknown as ListProductsResponse).items || [];
        setProducts(list);
        const act = out.flashActivity || null;
        setFlashActivity(act);
        const id = out.flashActivityID || act?.activityID || act?.activity_id || "";
        setActivityID(id);
        setMessage("");
      })
      .catch(async (e) => {
        const msg = String(e);
        if (msg.includes("404")) {
          try {
            await loadLegacyProducts();
            return;
          } catch (legacyErr) {
            setMessage(`加载商品失败：${String(legacyErr)}`);
            return;
          }
        }
        setMessage(`加载商品失败：${msg}`);
      });
  }, []);

  const reserve = async (productID: string) => {
    if (!hasUserToken()) {
      setMessage("请先到 /login 登录后再参与秒杀");
      return;
    }
    if (!activityID) {
      setMessage("当前没有进行中的秒杀活动");
      return;
    }
    if (flashPhaseState === "pending") {
      setMessage(`秒杀尚未开始，开始时间：${formatFlashWindow(flashStart, flashEnd)}`);
      return;
    }
    if (flashPhaseState === "ended") {
      setMessage("秒杀活动已结束");
      return;
    }
    const userID = localStorage.getItem("minimall_user_id") || "guest";
    const idemKey = `flash:${activityID}:${productID}:${userID}`;
    setMessage("抢购中...");
    try {
      const out = await authedRequest<ReservationResp>(`/flash-sales/${activityID}/reserve`, {
        method: "POST",
        body: JSON.stringify({
          productId: productID,
          quantity: 1,
          idempotencyKey: idemKey
        })
      });
      const reservationID =
        out.reservationID || out.reservationId || out.reservation?.reservationID || out.reservation?.reservationId || "";
      if (!reservationID) {
        setMessage("预占成功，但未返回凭证 ID，请到购物车查看");
        navigate("/cart");
        return;
      }
      setMessage(`秒杀预占成功，请在 15 分钟内去购物车提交订单`);
      localStorage.setItem("minimall_last_reservation_id", reservationID);
      localStorage.setItem("minimall_last_reservation_product_id", productID);
      const flashSku = flashActivity?.skus?.find((s) => (s.productId || s.productID) === productID);
      const flashPrice = flashSku?.flashPriceCents;
      const target = products.find((p) => p.productID === productID);
      if (target) {
        await setCartItems([
          {
            productID: target.productID,
            name: target.name,
            price: flashPrice ?? target.price,
            quantity: 1
          }
        ]);
      }
      navigate("/cart");
    } catch (e) {
      const msg = friendlyAPIError(String(e));
      if (msg.includes("限购") && localStorage.getItem("minimall_last_reservation_id")) {
        setMessage(`${msg} 正在跳转购物车…`);
        navigate("/cart");
        return;
      }
      setMessage(`秒杀失败：${msg}`);
    }
  };

  const addProductToCart = async (product: Product) => {
    if (!hasUserToken()) {
      setMessage("请先登录后再加入购物车");
      return;
    }
    try {
      await addToCart({ productID: product.productID, name: product.name, price: product.price }, 1);
      setMessage(`已加入购物车：${product.name}`);
    } catch (e) {
      setMessage(`加入购物车失败：${String(e)}`);
    }
  };

  const buyNow = async (product: Product) => {
    if (!hasUserToken()) {
      setMessage("请先登录后再购买");
      return;
    }
    try {
      await setCartItems([{ productID: product.productID, name: product.name, price: product.price, quantity: 1 }]);
      navigate("/cart");
    } catch (e) {
      setMessage(`操作失败：${String(e)}`);
    }
  };

  const shown = products.filter((p) =>
    `${p.name} ${p.productID} ${p.spec || ""}`.toLowerCase().includes(keyword.toLowerCase().trim())
  );
  const flashSkuSet = new Set(
    (flashActivity?.skus || []).map((v) => v.productId || v.productID).filter(Boolean) as string[]
  );
  const flashProducts = shown.filter((p) => flashSkuSet.has(p.productID));
  const normalProducts = shown.filter((p) => !flashSkuSet.has(p.productID));

  const flashTimeHint = useMemo(() => {
    if (!flashStart && !flashEnd) return "";
    const window = formatFlashWindow(flashStart, flashEnd);
    if (flashPhaseState === "pending" && flashStart) {
      return `${flashPhaseLabel("pending")} · ${window} · 距开始 ${formatCountdown(flashStart - nowTick)}`;
    }
    if (flashPhaseState === "active" && flashEnd) {
      return `${flashPhaseLabel("active")} · ${window} · 距结束 ${formatCountdown(flashEnd - nowTick)}`;
    }
    return `${flashPhaseLabel(flashPhaseState)} · ${window}`;
  }, [flashStart, flashEnd, flashPhaseState, nowTick]);

  return (
    <section className="storefront-home">
      <div className="storefront-hero">
        <div>
          <p className="publish-eyebrow">MiniMall Store</p>
          <h1>发现好物，立即下单</h1>
          <p className="tip">支持普通购买与秒杀预占，购物车与订单全流程可视化。</p>
        </div>
        <div className="hero-actions">
          <Link to="/me">个人中心</Link>
          <Link to="/cart">去购物车</Link>
        </div>
      </div>

      <div className="card">
        <label>
          搜索商品
          <input placeholder="输入商品名 / 商品ID" value={keyword} onChange={(e) => setKeyword(e.target.value)} />
        </label>
        {activityID ? (
          <>
            <p className="tip">
              当前秒杀：<span className="mono">{activityID}</span>
            </p>
            {flashTimeHint ? <p className="tip tip-success">{flashTimeHint}</p> : null}
          </>
        ) : (
          <p className="tip">当前暂无可用秒杀活动</p>
        )}
        <p className="tip">{message}</p>
      </div>

      {flashProducts.length > 0 ? (
        <div className="card">
          <h3>限时秒杀</h3>
          <p className="tip">
            {flashActivity?.title || "秒杀商品"}
            {flashTimeHint ? ` · ${flashTimeHint}` : ""}
          </p>
          <div className="product-grid">
            {flashProducts.map((p) => {
              const sku = flashActivity?.skus?.find((s) => (s.productId || s.productID) === p.productID);
              const flashPrice = sku?.flashPriceCents;
              const remain = sku?.remaining;
              return (
              <article key={`flash-${p.productID}`} className="card highlight">
                <h3>{p.name}</h3>
                {flashPrice != null ? (
                  <p>
                    秒杀价: <strong>¥{(flashPrice / 100).toFixed(2)}</strong>
                    <span className="tip"> 日常价 ¥{(p.price / 100).toFixed(2)}</span>
                  </p>
                ) : (
                  <p>日常价: ¥{(p.price / 100).toFixed(2)}</p>
                )}
                {remain != null ? <p className="tip">剩余 {remain} 件</p> : null}
                <p className="mono">{p.productID}</p>
                <div className="actions">
                  <Link to={`/products/${p.productID}`}>查看详情</Link>
                  <button onClick={() => reserve(p.productID)} disabled={flashPhaseState !== "active"}>
                    {flashPhaseState === "pending" ? "未开始" : flashPhaseState === "ended" ? "已结束" : "立即秒杀"}
                  </button>
                  <button onClick={() => void addProductToCart(p)}>加入购物车</button>
                </div>
              </article>
            );
            })}
          </div>
        </div>
      ) : null}

      <div className="product-grid">
        {normalProducts.map((p) => (
          <article key={p.productID} className="card">
            <h3>{p.name}</h3>
            <p>价格: ¥{(p.price / 100).toFixed(2)}</p>
            <p className="tip">{p.spec || "标准款"}</p>
            <p className="mono">{p.productID}</p>
            <div className="actions">
              <Link to={`/products/${p.productID}`}>查看详情</Link>
              <button onClick={() => void addProductToCart(p)}>加入购物车</button>
              <button onClick={() => void buyNow(p)}>立即购买</button>
              <button onClick={() => reserve(p.productID)}>秒杀预占</button>
            </div>
          </article>
        ))}
      </div>
      {shown.length === 0 ? (
        <div className="card">
          <h3>暂无匹配商品</h3>
          <p className="tip">请调整搜索条件，或由管理员先发布商品。</p>
        </div>
      ) : null}
    </section>
  );
}
