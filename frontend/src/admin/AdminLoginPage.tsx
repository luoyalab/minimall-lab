import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { apiRequest, setAdminToken } from "../lib/api";
import Feedback from "../components/Feedback";

type AdminLoginResp = { token: string; username: string };

export default function AdminLoginPage() {
  const navigate = useNavigate();
  const [username, setUsername] = useState("admin");
  const [password, setPassword] = useState("");
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<"info" | "success" | "error">("info");

  const login = async () => {
    if (!username || !password) {
      setMessageType("error");
      setMessage("请输入管理员账号和密码");
      return;
    }
    setMessageType("info");
    setMessage("登录中...");
    try {
      const out = await apiRequest<AdminLoginResp>("/admin/auth/login", {
        method: "POST",
        body: JSON.stringify({ username, password })
      });
      setAdminToken(out.token);
      setMessageType("success");
      setMessage(`登录成功：${out.username}，正在进入后台...`);
      navigate("/admin/products");
    } catch (e) {
      setMessageType("error");
      setMessage(`登录失败：${String(e)}`);
    }
  };

  return (
    <section>
      <h1>管理员登录</h1>
      <div className="card">
        <label>
          账号
          <input value={username} onChange={(e) => setUsername(e.target.value)} placeholder="admin" />
        </label>
        <label>
          密码
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            placeholder="默认见 configs/api-gateway.yml"
          />
        </label>
        <button onClick={login}>登录后台</button>
        <Feedback message={message} type={messageType} />
        <p className="tip">本地默认账号：admin / minimall-admin</p>
      </div>
    </section>
  );
}
