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

  const formatPrice = (price: number) => `¥${(price / 100).toFixed(2)}`;

  const renderProduct = (p: Product, variant: "flash" | "normal") => {
    const sku = flashActivity?.skus?.find((s) => (s.productId || s.productID) === p.productID);
    const flashPrice = sku?.flashPriceCents;
    const remain = sku?.remaining;
    const isFlash = variant === "flash";
    return (
      <article key={`${variant}-${p.productID}`} className={isFlash ? "product-card flash-card" : "product-card"}>
        <Link className="product-media" to={`/products/${p.productID}`} aria-label={`查看 ${p.name}`}>
          {p.imageURL ? <img src={p.imageURL} alt={p.name} /> : <span>{p.name.slice(0, 1).toUpperCase()}</span>}
        </Link>
        <div className="product-body">
          <div className="product-title-row">
            <h3>{p.name}</h3>
            {isFlash ? <span className="status-pill danger">秒杀</span> : <span className="status-pill">现货</span>}
          </div>
          <p className="product-spec">{p.spec || "标准款"}</p>
          <p className="mono product-id">{p.productID}</p>
          <div className="price-row">
            <strong>{formatPrice(flashPrice ?? p.price)}</strong>
            {flashPrice != null ? <span>{formatPrice(p.price)}</span> : null}
          </div>
          {remain != null ? <p className="stock-line">剩余 {remain} 件</p> : null}
        </div>
        <div className="product-actions">
          <Link to={`/products/${p.productID}`}>详情</Link>
          {isFlash ? (
            <button className="primary" onClick={() => reserve(p.productID)} disabled={flashPhaseState !== "active"}>
              {flashPhaseState === "pending" ? "未开始" : flashPhaseState === "ended" ? "已结束" : "立即抢购"}
            </button>
          ) : (
            <button className="primary" onClick={() => void buyNow(p)}>立即购买</button>
          )}
          <button onClick={() => void addProductToCart(p)}>加入购物车</button>
        </div>
      </article>
    );
  };

  return (
    <section className="storefront-home">
      <div className="storefront-hero commerce-hero">
        <div className="hero-copy">
          <p className="publish-eyebrow">MiniMall Store</p>
          <h1>精选商品，即刻购买</h1>
          <p>从选购、购物车、下单到支付，全流程可追踪；后台可发布商品并管理秒杀活动。</p>
          <div className="hero-metrics">
            <span><strong>{products.length}</strong> 件在售</span>
            <span><strong>{flashProducts.length}</strong> 件秒杀</span>
            <span><strong>{hasUserToken() ? "已登录" : "游客"}</strong> 状态</span>
          </div>
        </div>
        <div className="hero-actions">
          <Link to="/me">个人中心</Link>
          <Link to="/cart">去购物车</Link>
        </div>
      </div>

      <div className="shop-toolbar">
        <label className="search-box">
          <span>搜索商品</span>
          <input placeholder="输入商品名、规格或商品 ID" value={keyword} onChange={(e) => setKeyword(e.target.value)} />
        </label>
        <div className="flash-summary">
          <span className={activityID ? "status-pill danger" : "status-pill muted"}>{activityID ? "秒杀开启" : "暂无秒杀"}</span>
          <p>{activityID ? flashTimeHint || `活动 ${activityID}` : "管理员发布秒杀后会显示在这里"}</p>
        </div>
        {message ? <p className="toolbar-message">{message}</p> : null}
      </div>

      {flashProducts.length > 0 ? (
        <section className="product-section flash-section">
          <div className="section-heading">
            <div>
              <p className="publish-eyebrow">Flash Sale</p>
              <h2>{flashActivity?.title || "限时秒杀"}</h2>
            </div>
            <p>{flashTimeHint}</p>
          </div>
          <div className="product-grid">{flashProducts.map((p) => renderProduct(p, "flash"))}</div>
        </section>
      ) : null}

      <section className="product-section">
        <div className="section-heading">
          <div>
            <p className="publish-eyebrow">Catalog</p>
            <h2>全部商品</h2>
          </div>
          <p>共 {shown.length} 个匹配商品</p>
        </div>
        <div className="product-grid">{normalProducts.map((p) => renderProduct(p, "normal"))}</div>
      </section>
      {shown.length === 0 ? (
        <div className="empty-state">
          <h3>暂无匹配商品</h3>
          <p className="tip">请调整搜索条件，或由管理员先发布商品。</p>
        </div>
      ) : null}
    </section>
  );
}
