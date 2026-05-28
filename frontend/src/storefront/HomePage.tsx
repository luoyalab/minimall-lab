import { useEffect, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { apiRequest, authedRequest, hasUserToken } from "../lib/api";
import type { ListProductsResponse, Product } from "./types";
import { addToCart, setCartItems } from "./cart";

type Reservation = { reservationID: string };

export default function HomePage() {
  const navigate = useNavigate();
  const [products, setProducts] = useState<Product[]>([]);
  const [activityID, setActivityID] = useState(
    localStorage.getItem("minimall_current_flash_activity_id") || ""
  );
  const [message, setMessage] = useState("");

  useEffect(() => {
    apiRequest<ListProductsResponse>("/products?page=1&pageSize=20")
      .then((out) => setProducts(out.items || []))
      .catch((e) => setMessage(`加载商品失败：${String(e)}`));
  }, []);

  const reserve = async (productID: string) => {
    if (!hasUserToken()) {
      setMessage("请先到 /login 登录后再参与秒杀");
      return;
    }
    if (!activityID) {
      setMessage("请先输入秒杀活动 ID");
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
        setCartItems([{ productID: target.productID, name: target.name, price: target.price, quantity: 1 }]);
      }
      navigate("/cart");
    } catch (e) {
      setMessage(`秒杀失败：${String(e)}`);
    }
  };

  const addProductToCart = (product: Product) => {
    addToCart({ productID: product.productID, name: product.name, price: product.price }, 1);
    setMessage(`已加入购物车：${product.name}`);
  };

  return (
    <section>
      <h1>商城首页</h1>
      <div className="card">
        <label>
          秒杀活动 ID
          <input
            placeholder="例如: fs_20260527_01"
            value={activityID}
            onChange={(e) => setActivityID(e.target.value)}
          />
        </label>
        <p className="tip">{message}</p>
      </div>
      <div className="product-grid">
        {products.map((p) => (
          <article key={p.productID} className="card">
            <h3>{p.name}</h3>
            <p>价格: {p.price}</p>
            <p className="mono">{p.productID}</p>
            <div className="actions">
              <Link to={`/products/${p.productID}`}>查看详情</Link>
              <button onClick={() => addProductToCart(p)}>加入购物车</button>
              <button onClick={() => reserve(p.productID)}>秒杀预占</button>
            </div>
          </article>
        ))}
      </div>
    </section>
  );
}
