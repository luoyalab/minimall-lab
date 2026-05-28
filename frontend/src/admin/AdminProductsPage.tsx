import { useState } from "react";
import { adminRequest, apiRequest, hasAdminAuth } from "../lib/api";
import type { ListProductsResponse, Product } from "../storefront/types";
import Feedback from "../components/Feedback";

type FeedbackType = "info" | "success" | "error";

export default function AdminProductsPage() {
  const [productID, setProductID] = useState("");
  const [name, setName] = useState("");
  const [price, setPrice] = useState(0);
  const [quantity, setQuantity] = useState(0);
  const [list, setList] = useState<Product[]>([]);
  const [detail, setDetail] = useState<Product | null>(null);
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<FeedbackType>("info");

  const createProduct = async () => {
    if (!hasAdminAuth()) {
      setMessageType("error");
      setMessage("请先在 /admin-login 完成管理员登录");
      return;
    }
    setMessageType("info");
    setMessage("创建商品中...");
    try {
      await adminRequest("/products", {
        method: "POST",
        body: JSON.stringify({ productID, name, price })
      });
      setMessageType("success");
      setMessage("商品创建成功");
    } catch (e) {
      setMessageType("error");
      setMessage(`创建商品失败：${String(e)}`);
    }
  };

  const setInventory = async () => {
    if (!hasAdminAuth()) {
      setMessageType("error");
      setMessage("请先在 /admin-login 完成管理员登录");
      return;
    }
    setMessageType("info");
    setMessage("更新库存中...");
    try {
      await adminRequest("/inventory", {
        method: "POST",
        body: JSON.stringify({ productID, quantity })
      });
      setMessageType("success");
      setMessage("库存更新成功");
    } catch (e) {
      setMessageType("error");
      setMessage(`库存更新失败：${String(e)}`);
    }
  };

  const queryList = async () => {
    setMessageType("info");
    setMessage("查询商品列表中...");
    try {
      const out = await apiRequest<ListProductsResponse>("/products?page=1&pageSize=50");
      setList(out.items || []);
      setMessageType("success");
      setMessage(`商品列表加载完成：${(out.items || []).length} 条`);
    } catch (e) {
      setMessageType("error");
      setMessage(`查询商品列表失败：${String(e)}`);
    }
  };

  const queryDetail = async () => {
    if (!productID) {
      setMessageType("error");
      setMessage("请输入商品 ID");
      return;
    }
    setMessageType("info");
    setMessage("查询商品详情中...");
    try {
      const out = await apiRequest<Product>(`/products/${productID}`);
      setDetail(out);
      setMessageType("success");
      setMessage(`商品详情加载成功：${out.productID}`);
    } catch (e) {
      setMessageType("error");
      setMessage(`查询商品详情失败：${String(e)}`);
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
        <button onClick={queryList}>查询商品列表</button>
        <button onClick={queryDetail}>查询商品详情</button>
      </div>
      <Feedback message={message} type={messageType} />
      {detail ? (
        <div className="card">
          <h3>商品详情</h3>
          <p className="mono">ID: {detail.productID}</p>
          <p>名称: {detail.name}</p>
          <p>价格: {detail.price}</p>
          <p>规格: {detail.spec || "-"}</p>
        </div>
      ) : null}
      <div className="table-wrap">
        <table className="table">
          <thead>
            <tr>
              <th>Product ID</th>
              <th>Name</th>
              <th>Price</th>
              <th>Spec</th>
            </tr>
          </thead>
          <tbody>
            {list.map((p) => (
              <tr key={p.productID}>
                <td className="mono">{p.productID}</td>
                <td>{p.name}</td>
                <td>{p.price}</td>
                <td>{p.spec || "-"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
