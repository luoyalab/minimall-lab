import { NavLink, Outlet } from "react-router-dom";
import { clearAdminAuth, hasAdminAuth } from "../lib/api";
import Feedback from "../components/Feedback";

export default function AdminLayout() {
  const loggedIn = hasAdminAuth();

  return (
    <section>
      <h1>后台管理</h1>
      {!loggedIn ? <Feedback message="请先在 /admin-login 完成管理员登录" type="error" /> : null}
      <div className="admin-nav">
        <NavLink to="/admin">总览</NavLink>
        <NavLink to="/admin/publish">发布商品</NavLink>
        <NavLink to="/admin/products">商品查询</NavLink>
        <NavLink to="/admin/orders">订单</NavLink>
        <NavLink to="/admin/flash-sales">秒杀</NavLink>
        <button
          onClick={() => {
            clearAdminAuth();
            window.location.href = "/admin-login";
          }}
        >
          退出后台
        </button>
      </div>
      <Outlet />
    </section>
  );
}
