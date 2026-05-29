import { useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import { apiRequest, authedRequest, hasUserToken } from "../lib/api";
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
      setMessage(`下单失败：${String(e)}`);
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
      setMessage(`加入购物车失败：${String(e)}`);
    }
  };

  if (!product) {
    return <p>{message || "加载中..."}</p>;
  }

  return (
    <section>
      <h1>{product.name}</h1>
      <div className="card">
        <p>商品ID：{product.productID}</p>
        <p>价格：{product.price}</p>
        <p>规格：{product.spec || "-"}</p>
        <label>
          数量
          <input
            type="number"
            min={1}
            value={quantity}
            onChange={(e) => setQuantity(Math.max(1, Number(e.target.value || 1)))}
          />
        </label>
        <button onClick={createOrder}>立即下单</button>
        <button onClick={pushToCart}>加入购物车</button>
        <p>{message}</p>
      </div>
    </section>
  );
}
