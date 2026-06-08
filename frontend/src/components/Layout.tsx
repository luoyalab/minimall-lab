import { Link, NavLink, Outlet } from "react-router-dom";

export default function Layout() {
  return (
    <div className="app-shell">
      <header className="header">
        <Link to="/" className="brand">
          MiniMall
        </Link>
        <nav className="nav">
          <NavLink to="/">商城首页</NavLink>
          <NavLink to="/me">个人中心</NavLink>
          <NavLink to="/cart">购物车</NavLink>
          <NavLink to="/orders">订单</NavLink>
          <NavLink to="/login">用户登录</NavLink>
          <a href="/admin-login" className="nav-admin-link">
            运营后台
          </a>
        </nav>
      </header>
      <main className="page">
        <Outlet />
      </main>
    </div>
  );
}
