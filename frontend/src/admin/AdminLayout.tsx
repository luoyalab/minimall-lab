import { NavLink, Outlet } from "react-router-dom";

export default function AdminLayout() {
  return (
    <section>
      <h1>后台管理</h1>
      <div className="admin-nav">
        <NavLink to="/admin">总览</NavLink>
        <NavLink to="/admin/products">商品</NavLink>
        <NavLink to="/admin/orders">订单</NavLink>
        <NavLink to="/admin/flash-sales">秒杀</NavLink>
      </div>
      <Outlet />
    </section>
  );
}
