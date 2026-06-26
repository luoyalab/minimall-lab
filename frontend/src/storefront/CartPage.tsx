import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { authedRequest, hasUserToken } from "../lib/api";
import type { Order } from "./types";
import {
  clearCart,
  fetchCartItems,
  removeCartItem,
  setCartItems,
  updateCartQty,
  type CartItem
} from "./cart";
import Feedback from "../components/Feedback";

export default function CartPage() {
  const [items, setItems] = useState<CartItem[]>([]);
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<"info" | "success" | "error">("info");
  const [loading, setLoading] = useState(false);
  const [reservationID, setReservationID] = useState(localStorage.getItem("minimall_last_reservation_id") || "");
  const [reservedProductID] = useState(localStorage.getItem("minimall_last_reservation_product_id") || "");

  const total = useMemo(() => items.reduce((sum, v) => sum + v.price * v.quantity, 0), [items]);

  const loadCart = async () => {
    if (!hasUserToken()) {
      setMessageType("error");
      setMessage("请先登录后查看购物车");
      setItems([]);
      return;
    }
    setLoading(true);
    try {
      const list = await fetchCartItems();
      setItems(list);
      setMessageType("info");
      setMessage(list.length ? `购物车共 ${list.length} 种商品` : "购物车为空");
    } catch (e) {
      setMessageType("error");
      setMessage(`加载购物车失败：${String(e)}`);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void loadCart();
  }, []);

  useEffect(() => {
    if (!reservationID || !reservedProductID || items.length === 0) return;
    const target = items.find((v) => v.productID === reservedProductID);
    if (!target) return;
    if (items.length === 1 && items[0].quantity === 1) return;
    void setCartItems([{ ...target, quantity: 1 }]).then(setItems);
  }, [reservationID, reservedProductID, items]);

  const updateQty = async (productID: string, quantity: number) => {
    try {
      const next = await updateCartQty(productID, Math.max(1, quantity));
      setItems(next);
    } catch (e) {
      setMessageType("error");
      setMessage(`更新数量失败：${String(e)}`);
    }
  };

  const removeItem = async (productID: string) => {
    try {
      const next = await removeCartItem(productID);
      setItems(next);
    } catch (e) {
      setMessageType("error");
      setMessage(`移除失败：${String(e)}`);
    }
  };

  const createOrder = async () => {
    if (!hasUserToken()) {
      setMessageType("error");
      setMessage("请先到 /login 登录");
      return;
    }
    if (items.length === 0) {
      setMessageType("error");
      setMessage("购物车为空");
      return;
    }
    if (reservationID && items.length !== 1) {
      setMessageType("error");
      setMessage("使用秒杀凭证下单时，购物车必须仅有一个商品");
      return;
    }
    setMessageType("info");
    setMessage("下单中...");
    try {
      const order = await authedRequest<Order>("/orders", {
        method: "POST",
        body: JSON.stringify({
          reservationID: reservationID || undefined,
          items: items.map((v) => ({ productID: v.productID, quantity: v.quantity }))
        })
      });
      await clearCart();
      setItems([]);
      setMessageType("success");
      setMessage(`下单成功：${order.orderID}，请到我的订单支付`);
    } catch (e) {
      setMessageType("error");
      setMessage(`下单失败：${String(e)}`);
    }
  };

  return (
    <section className="cart-page">
      <div className="section-heading">
        <div>
          <p className="publish-eyebrow">Shopping Cart</p>
          <h1>购物车与下单确认</h1>
        </div>
        <Link to="/">继续选购</Link>
      </div>
      <div className="cart-layout">
        <div className="cart-items">
          {items.map((item) => (
            <article className="cart-item" key={item.productID}>
              <div className="cart-thumb">{item.name.slice(0, 1)}</div>
              <div className="cart-info">
                <h3>{item.name}</h3>
                <p className="mono">{item.productID}</p>
                <p>单价: ¥{(item.price / 100).toFixed(2)}</p>
              </div>
              <label className="qty-control">
                <span>数量</span>
                <input
                  type="number"
                  min={1}
                  value={item.quantity}
                  disabled={Boolean(reservationID)}
                  onChange={(e) => void updateQty(item.productID, Number(e.target.value || 1))}
                />
              </label>
              <div className="cart-line-total">
                <strong>¥{((item.price * item.quantity) / 100).toFixed(2)}</strong>
                <button disabled={Boolean(reservationID)} onClick={() => void removeItem(item.productID)}>
                  移除
                </button>
              </div>
            </article>
          ))}
          {!loading && items.length === 0 ? (
            <div className="empty-state">
              <h3>购物车暂无商品</h3>
              <p className="tip">去首页挑选商品，或参与正在进行的秒杀活动。</p>
              <Link to="/">返回商城首页</Link>
            </div>
          ) : null}
        </div>

        <aside className="checkout-panel">
          <h2>订单摘要</h2>
        {reservationID ? (
          <label>
            秒杀凭证（自动带入）
            <input value={reservationID} onChange={(e) => setReservationID(e.target.value)} />
          </label>
        ) : null}
          <div className="summary-row"><span>商品种类</span><strong>{items.length}</strong></div>
          <div className="summary-row"><span>商品件数</span><strong>{items.reduce((sum, v) => sum + v.quantity, 0)}</strong></div>
          <div className="summary-total"><span>当前总价</span><strong>¥{(total / 100).toFixed(2)}</strong></div>
        <div className="actions">
          <button className="primary" onClick={createOrder} disabled={loading || items.length === 0}>
            提交订单
          </button>
          <button onClick={loadCart} disabled={loading}>
            {loading ? "加载中..." : "刷新购物车"}
          </button>
          <Link to="/orders">我的订单</Link>
        </div>
        <Feedback message={message} type={messageType} />
        </aside>
      </div>
    </section>
  );
}
