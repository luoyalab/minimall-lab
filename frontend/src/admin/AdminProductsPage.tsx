import { useState } from "react";
import { apiRequest } from "../lib/api";

export default function AdminProductsPage() {
  const [productID, setProductID] = useState("");
  const [name, setName] = useState("");
  const [price, setPrice] = useState(0);
  const [quantity, setQuantity] = useState(0);
  const [message, setMessage] = useState("");

  const createProduct = async () => {
    setMessage("创建商品中...");
    try {
      await apiRequest("/products", {
        method: "POST",
        body: JSON.stringify({ productID, name, price })
      });
      setMessage("商品创建成功");
    } catch (e) {
      setMessage(`创建商品失败：${String(e)}`);
    }
  };

  const setInventory = async () => {
    setMessage("更新库存中...");
    try {
      await apiRequest("/inventory", {
        method: "POST",
        body: JSON.stringify({ productID, quantity })
      });
      setMessage("库存更新成功");
    } catch (e) {
      setMessage(`库存更新失败：${String(e)}`);
    }
  };

  return (
    <div className="card">
      <h2>商品与库存管理</h2>
      <label>
        商品 ID
        <input value={productID} onChange={(e) => setProductID(e.target.value)} />
      </label>
      <label>
        商品名称
        <input value={name} onChange={(e) => setName(e.target.value)} />
      </label>
      <label>
        商品价格
        <input type="number" value={price} onChange={(e) => setPrice(Number(e.target.value || 0))} />
      </label>
      <label>
        库存数量
        <input type="number" value={quantity} onChange={(e) => setQuantity(Number(e.target.value || 0))} />
      </label>
      <div className="actions">
        <button onClick={createProduct}>创建商品</button>
        <button onClick={setInventory}>设置库存</button>
      </div>
      <p className="tip">{message}</p>
    </div>
  );
}
