import { NavLink, Outlet, useLocation } from "react-router-dom";
import { clearAdminAuth, hasAdminAuth } from "../lib/api";
import "./admin.css";

const NAV = [
  { to: "/admin", label: "总览", icon: "◉", end: true },
  { to: "/admin/publish", label: "发布商品", icon: "＋" },
  { to: "/admin/products", label: "商品管理", icon: "▣" },
  { to: "/admin/orders", label: "订单", icon: "☰" },
  { to: "/admin/flash-sales", label: "秒杀", icon: "⚡" }
] as const;

const PAGE_TITLES: Record<string, string> = {
  "/admin": "运营总览",
  "/admin/publish": "发布商品",
  "/admin/products": "商品管理",
  "/admin/orders": "订单运营",
  "/admin/flash-sales": "秒杀活动"
};

export default function AdminLayout() {
  const location = useLocation();
  const loggedIn = hasAdminAuth();
  const title = PAGE_TITLES[location.pathname] || "后台管理";

  return (
    <div className="admin-shell">
      <aside className="admin-sidebar">
        <div className="admin-sidebar__brand">
          <strong>MiniMall</strong>
          <span>运营后台</span>
        </div>
        <nav className="admin-sidebar__nav">
          {NAV.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              end={"end" in item ? item.end : false}
              className={({ isActive }) => `admin-sidebar__link${isActive ? " active" : ""}`}
            >
              <span className="admin-sidebar__icon">{item.icon}</span>
              {item.label}
            </NavLink>
          ))}
        </nav>
        <div className="admin-sidebar__foot">
          <a href="/" target="_blank" rel="noreferrer">
            打开商城前台 ↗
          </a>
          <button
            type="button"
            className="admin-sidebar__logout"
            onClick={() => {
              clearAdminAuth();
              window.location.href = "/admin-login";
            }}
          >
            退出登录
          </button>
        </div>
      </aside>

      <div className="admin-main">
        <header className="admin-topbar">
          <h1>{title}</h1>
          <span className="admin-topbar__meta">
            {loggedIn ? "已登录管理员" : "未登录 — 部分操作不可用"}
          </span>
        </header>
        <div className="admin-content">
          {!loggedIn ? (
            <div className="admin-alert admin-alert--error">
              请先在 <a href="/admin-login">管理员登录</a> 页完成认证（账号 admin / minimall-admin）
            </div>
          ) : null}
          <Outlet />
        </div>
      </div>
    </div>
  );
}
