import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { adminRequest, apiRequest, hasAdminAuth } from "../lib/api";
import type { ListProductsResponse, Product } from "../storefront/types";
import AdminDataTable from "./components/AdminDataTable";
import AdminField from "./components/AdminField";
import AdminPageHeader from "./components/AdminPageHeader";
import AdminPanel from "./components/AdminPanel";
import { formatYuan } from "./format";

export default function AdminProductsPage() {
  const [productID, setProductID] = useState("");
  const [name, setName] = useState("");
  const [price, setPrice] = useState(19900);
  const [quantity, setQuantity] = useState(100);
  const [list, setList] = useState<Product[]>([]);
  const [detail, setDetail] = useState<Product | null>(null);
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<"info" | "success" | "error">("info");
  const [loading, setLoading] = useState(false);

  const queryList = async (silent = false) => {
    setLoading(true);
    try {
      const out = await apiRequest<ListProductsResponse>("/products?page=1&pageSize=50");
      const items = out.items || [];
      setList(items);
      if (!silent) {
        setMessageType("success");
        setMessage(`已加载 ${items.length} 件商品`);
      }
    } catch (e) {
      setMessageType("error");
      setMessage(`加载失败：${String(e)}`);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void queryList(true);
  }, []);

  const createProduct = async () => {
    if (!hasAdminAuth()) {
      setMessageType("error");
      setMessage("请先完成管理员登录");
      return;
    }
    if (!name.trim()) {
      setMessageType("error");
      setMessage("请填写商品名称");
      return;
    }
    try {
      await adminRequest("/products", {
        method: "POST",
        body: JSON.stringify({
          ...(productID.trim() ? { productID: productID.trim() } : {}),
          name: name.trim(),
          price
        })
      });
      setMessageType("success");
      setMessage("商品创建成功");
      await queryList(true);
    } catch (e) {
      setMessageType("error");
      setMessage(`创建失败：${String(e)}`);
    }
  };

  const setInventory = async () => {
    if (!hasAdminAuth()) {
      setMessageType("error");
      setMessage("请先完成管理员登录");
      return;
    }
    if (!productID.trim()) {
      setMessageType("error");
      setMessage("请填写商品 ID");
      return;
    }
    try {
      await adminRequest("/inventory", {
        method: "POST",
        body: JSON.stringify({ productID: productID.trim(), quantity })
      });
      setMessageType("success");
      setMessage("库存已更新");
    } catch (e) {
      setMessageType("error");
      setMessage(`库存更新失败：${String(e)}`);
    }
  };

  const queryDetail = async (id: string) => {
    const pid = id || productID.trim();
    if (!pid) return;
    setProductID(pid);
    try {
      const out = await apiRequest<Product>(`/products/${pid}`);
      setDetail(out);
      setMessageType("success");
      setMessage(`已选中：${out.name}`);
    } catch (e) {
      setMessageType("error");
      setMessage(`查询失败：${String(e)}`);
    }
  };

  return (
    <div className="admin-page">
      <AdminPageHeader
        eyebrow="Catalog"
        title="商品管理"
        subtitle="维护 SKU 与库存；推荐新商品使用「发布商品」一键上架"
        actions={
          <>
            <Link to="/admin/publish" className="admin-btn admin-btn--ghost">
              一键发布
            </Link>
            <button type="button" className="admin-btn admin-btn--ghost" disabled={loading} onClick={() => queryList()}>
              {loading ? "刷新中..." : "刷新列表"}
            </button>
          </>
        }
      />

      {message ? (
        <div className={`admin-alert admin-alert--${messageType === "error" ? "error" : messageType === "success" ? "success" : "info"}`}>
          {message}
        </div>
      ) : null}

      <div className="admin-grid-2">
        <AdminPanel title="创建 / 维护">
          <div className="admin-grid-2">
            <AdminField label="商品 ID" value={productID} onChange={(e) => setProductID(e.target.value)} placeholder="可选" />
            <AdminField label="商品名称" value={name} onChange={(e) => setName(e.target.value)} />
            <AdminField label="售价（分）" type="number" value={price} onChange={(e) => setPrice(Number(e.target.value || 0))} />
            <AdminField label="库存" type="number" value={quantity} onChange={(e) => setQuantity(Number(e.target.value || 0))} />
          </div>
          <div className="admin-actions">
            <button type="button" className="admin-btn admin-btn--primary" onClick={createProduct}>
              创建商品
            </button>
            <button type="button" className="admin-btn" onClick={setInventory}>
              设置库存
            </button>
            <button type="button" className="admin-btn" onClick={() => queryDetail(productID)}>
              查看详情
            </button>
          </div>
        </AdminPanel>

        {detail ? (
          <AdminPanel title="当前选中">
            <p className="mono" style={{ margin: 0, fontSize: 13 }}>
              {detail.productID}
            </p>
            <p style={{ margin: "8px 0 0", fontSize: 18, fontWeight: 600 }}>{detail.name}</p>
            <p style={{ margin: "4px 0 0", color: "#64748b" }}>
              {formatYuan(detail.price)} · {detail.spec || "无规格"}
            </p>
          </AdminPanel>
        ) : null}
      </div>

      <AdminPanel title={`商品列表${list.length ? ` · ${list.length}` : ""}`}>
        <AdminDataTable
          loading={loading}
          rows={list}
          rowKey={(p) => p.productID}
          emptyTitle="暂无商品"
          emptyDescription="前往「发布商品」可一键上架并初始化库存"
          emptyAction={
            <Link to="/admin/publish" className="admin-btn admin-btn--primary">
              去发布
            </Link>
          }
          columns={[
            {
              key: "id",
              header: "商品 ID",
              className: "mono",
              render: (p) => (
                <button type="button" className="admin-chip" style={{ border: "none", background: "transparent", padding: 0 }} onClick={() => queryDetail(p.productID)}>
                  {p.productID}
                </button>
              )
            },
            { key: "name", header: "名称", render: (p) => p.name },
            { key: "price", header: "价格", render: (p) => formatYuan(p.price) },
            { key: "spec", header: "规格", render: (p) => p.spec || "—" }
          ]}
        />
      </AdminPanel>
    </div>
  );
}
