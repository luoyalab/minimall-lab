import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { apiRequest, setAdminToken } from "../lib/api";
import AdminField from "./components/AdminField";
import "./admin.css";

type AdminLoginResp = { token: string; username: string };

export default function AdminLoginPage() {
  const navigate = useNavigate();
  const [username, setUsername] = useState("admin");
  const [password, setPassword] = useState("minimall-admin");
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<"info" | "success" | "error">("info");
  const [busy, setBusy] = useState(false);

  const login = async () => {
    if (!username || !password) {
      setMessageType("error");
      setMessage("请输入管理员账号和密码");
      return;
    }
    setBusy(true);
    setMessageType("info");
    setMessage("登录中...");
    try {
      const out = await apiRequest<AdminLoginResp>("/admin/auth/login", {
        method: "POST",
        body: JSON.stringify({ username, password })
      });
      setAdminToken(out.token);
      setMessageType("success");
      setMessage(`欢迎，${out.username}`);
      navigate("/admin");
    } catch (e) {
      setMessageType("error");
      setMessage(`登录失败：${String(e)}`);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="admin-login-page">
      <div className="admin-login-card">
        <div>
          <h1>运营后台</h1>
          <p className="admin-login-brand">MiniMall 管理控制台</p>
        </div>
        <AdminField label="管理员账号" value={username} onChange={(e) => setUsername(e.target.value)} autoComplete="username" />
        <AdminField
          label="密码"
          type="password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          autoComplete="current-password"
        />
        {message ? <div className={`admin-alert admin-alert--${messageType === "error" ? "error" : messageType === "success" ? "success" : "info"}`}>{message}</div> : null}
        <button type="button" className="admin-btn admin-btn--primary" disabled={busy} onClick={login}>
          {busy ? "登录中..." : "进入后台"}
        </button>
        <p className="admin-field__hint" style={{ textAlign: "center" }}>
          本地默认：admin / minimall-admin · <a href="/">返回商城</a>
        </p>
      </div>
    </div>
  );
}
