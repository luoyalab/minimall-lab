import { Link, NavLink } from "react-router-dom";
import type { PropsWithChildren } from "react";

export default function Layout({ children }: PropsWithChildren) {
  return (
    <div className="app-shell">
      <header className="header">
        <Link to="/" className="brand">
          MiniMall
        </Link>
        <nav className="nav">
          <NavLink to="/">商城</NavLink>
          <NavLink to="/cart">购物车</NavLink>
          <NavLink to="/orders">我的订单</NavLink>
          <NavLink to="/admin">后台</NavLink>
          <NavLink to="/admin-login">后台登录</NavLink>
          <NavLink to="/login">登录</NavLink>
        </nav>
      </header>
      <main className="page">{children}</main>
    </div>
  );
}
