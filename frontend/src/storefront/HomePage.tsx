import { useEffect, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { apiRequest, authedRequest, hasUserToken } from "../lib/api";
import type { ListProductsResponse, Product } from "./types";
import { addToCart, setCartItems } from "./cart";

type Reservation = { reservationID: string };
type FlashActivity = {
  activityID?: string;
  activity_id?: string;
  title?: string;
  status?: string;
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
    setMessage("抢购中...");
    try {
      const out = await authedRequest<Reservation>(`/flash-sales/${activityID}/reserve`, {
        method: "POST",
        body: JSON.stringify({
          productId: productID,
          quantity: 1,
          idempotencyKey: `${Date.now()}-${productID}`
        })
      });
      setMessage(`秒杀预占成功：${out.reservationID}`);
      localStorage.setItem("minimall_last_reservation_id", out.reservationID);
      localStorage.setItem("minimall_last_reservation_product_id", productID);
      const target = products.find((p) => p.productID === productID);
      if (target) {
        await setCartItems([{ productID: target.productID, name: target.name, price: target.price, quantity: 1 }]);
      }
      navigate("/cart");
    } catch (e) {
      setMessage(`秒杀失败：${String(e)}`);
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
        {activityID ? <p className="tip">当前秒杀活动：{activityID}</p> : <p className="tip">当前暂无可用秒杀活动</p>}
        <p className="tip">{message}</p>
      </div>

      {flashProducts.length > 0 ? (
        <div className="card">
          <h3>限时秒杀</h3>
          <p className="tip">{flashActivity?.title || "正在进行中的秒杀商品"}</p>
          <div className="product-grid">
            {flashProducts.map((p) => (
              <article key={`flash-${p.productID}`} className="card">
                <h3>{p.name}</h3>
                <p>日常价: ¥{(p.price / 100).toFixed(2)}</p>
                <p className="mono">{p.productID}</p>
                <div className="actions">
                  <Link to={`/products/${p.productID}`}>查看详情</Link>
                  <button onClick={() => reserve(p.productID)}>立即秒杀</button>
                  <button onClick={() => void addProductToCart(p)}>加入购物车</button>
                </div>
              </article>
            ))}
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
