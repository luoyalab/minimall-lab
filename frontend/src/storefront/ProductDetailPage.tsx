import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { apiRequest, authedRequest, hasUserToken } from "../lib/api";
import { friendlyAPIError } from "../lib/errors";
import type { Order, Product } from "./types";
import { addToCart } from "./cart";

export default function ProductDetailPage() {
  const { productID = "" } = useParams();
  const [product, setProduct] = useState<Product | null>(null);
  const [quantity, setQuantity] = useState(1);
  const [message, setMessage] = useState("");

  useEffect(() => {
    if (!productID) return;
    apiRequest<Product>(`/products/${productID}`)
      .then(setProduct)
      .catch((e) => setMessage(`加载商品失败：${String(e)}`));
  }, [productID]);

  const createOrder = async () => {
    if (!product) return;
	if (!hasUserToken()) {
	  setMessage("请先登录后再下单");
	  return;
	}
    setMessage("下单中...");
    try {
      const order = await authedRequest<Order>("/orders", {
        method: "POST",
        body: JSON.stringify({
          items: [{ productID: product.productID, quantity }]
        })
      });
      setMessage(`下单成功：${order.orderID}`);
      const ids = JSON.parse(localStorage.getItem("minimall_order_ids") || "[]") as string[];
      localStorage.setItem("minimall_order_ids", JSON.stringify([order.orderID, ...ids].slice(0, 20)));
    } catch (e) {
      setMessage(`下单失败：${friendlyAPIError(String(e))}`);
    }
  };

  const pushToCart = async () => {
    if (!product) return;
    if (!hasUserToken()) {
      setMessage("请先登录后再加入购物车");
      return;
    }
    try {
      await addToCart({ productID: product.productID, name: product.name, price: product.price }, quantity);
      setMessage("已加入购物车");
    } catch (e) {
      setMessage(`加入购物车失败：${friendlyAPIError(String(e))}`);
    }
  };

  if (!product) {
    return <p>{message || "加载中..."}</p>;
  }

  return (
    <section className="detail-page">
      <div className="detail-layout">
        <div className="detail-media">
          {product.imageURL ? <img src={product.imageURL} alt={product.name} /> : <span>{product.name.slice(0, 1)}</span>}
        </div>
        <div className="detail-panel">
          <Link className="back-link" to="/">返回商城首页</Link>
          <p className="publish-eyebrow">Product Detail</p>
          <h1>{product.name}</h1>
          <p className="detail-spec">{product.spec || "标准款"}</p>
          <p className="mono product-id">{product.productID}</p>
          <div className="detail-price">¥{(product.price / 100).toFixed(2)}</div>
          <div className="purchase-box">
            <label>
              数量
              <input
                type="number"
                min={1}
                max={99}
                value={quantity}
                onChange={(e) => setQuantity(Math.min(99, Math.max(1, Number(e.target.value || 1))))}
              />
            </label>
            <p>小计：<strong>¥{((product.price * quantity) / 100).toFixed(2)}</strong></p>
          </div>
          <div className="detail-actions">
            <button className="primary" onClick={createOrder}>立即下单</button>
            <button onClick={pushToCart}>加入购物车</button>
            <Link to="/cart">查看购物车</Link>
          </div>
          {message ? <p className="detail-message">{message}</p> : null}
          <div className="service-promises">
            <span>库存实时校验</span>
            <span>订单状态可追踪</span>
            <span>支持后台运营发布</span>
          </div>
        </div>
      </div>
    </section>
  );
}
