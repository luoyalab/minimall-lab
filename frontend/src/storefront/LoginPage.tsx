import { useState } from "react";
import { apiRequest, setUserToken } from "../lib/api";

type TokenResp = { token: string; userID: string };

export default function LoginPage() {
  const [userID, setUserID] = useState("u1");
  const [message, setMessage] = useState("");

  const onLogin = async () => {
    setMessage("登录中...");
    try {
      const out = await apiRequest<TokenResp>("/auth/token", {
        method: "POST",
        body: JSON.stringify({ userID })
      });
      setUserToken(out.token);
      setMessage(`登录成功：${out.userID}`);
    } catch (err) {
      setMessage(`登录失败：${String(err)}`);
    }
  };

  return (
    <section>
      <h1>用户登录</h1>
      <div className="card">
        <label>
          User ID
          <input value={userID} onChange={(e) => setUserID(e.target.value)} />
        </label>
        <button onClick={onLogin}>获取 JWT</button>
        <p>{message}</p>
      </div>
    </section>
  );
}
