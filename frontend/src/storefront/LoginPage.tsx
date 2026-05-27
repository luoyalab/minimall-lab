import { useState } from "react";
import { apiRequest, setUserToken } from "../lib/api";
import Feedback from "../components/Feedback";

type TokenResp = { token: string; userID: string };

export default function LoginPage() {
  const [userID, setUserID] = useState("u1");
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<"info" | "success" | "error">("info");

  const onLogin = async () => {
    setMessageType("info");
    setMessage("登录中...");
    try {
      const out = await apiRequest<TokenResp>("/auth/token", {
        method: "POST",
        body: JSON.stringify({ userID })
      });
      setUserToken(out.token);
      setMessageType("success");
      setMessage(`登录成功：${out.userID}。可去商城下单或参与秒杀`);
    } catch (err) {
      setMessageType("error");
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
        <Feedback message={message} type={messageType} />
      </div>
      <div className="card">
        <h3>用户操作路径</h3>
        <p>1. 登录后进入商城，创建商品订单：商城 -&gt; 商品详情/购物车 -&gt; 提交订单 -&gt; 我的订单支付。</p>
        <p>2. 参与秒杀：商城输入活动 ID -&gt; 秒杀预占 -&gt; 自动跳转购物车 -&gt; 提交秒杀订单。</p>
      </div>
    </section>
  );
}
