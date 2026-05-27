import { useState } from "react";
import { adminRequest, setAdminKey } from "../lib/api";
import Feedback from "../components/Feedback";

export default function AdminLoginPage() {
  const [adminKey, setKeyInput] = useState("");
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<"info" | "success" | "error">("info");

  const login = async () => {
    if (!adminKey) {
      setMessageType("error");
      setMessage("请输入管理员密钥");
      return;
    }
    setMessageType("info");
    setMessage("验证管理员权限中...");
    try {
      setAdminKey(adminKey);
      await adminRequest("/admin/overview");
      setMessageType("success");
      setMessage("管理员登录成功，可进入后台发布商品与配置秒杀");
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
          Admin Key
          <input
            value={adminKey}
            onChange={(e) => setKeyInput(e.target.value)}
            placeholder="例如 minimall-admin-key"
          />
        </label>
        <button onClick={login}>登录后台</button>
        <Feedback message={message} type={messageType} />
      </div>
    </section>
  );
}
