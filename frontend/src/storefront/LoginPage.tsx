import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { apiRequest, setUserToken } from "../lib/api";
import Feedback from "../components/Feedback";

type AuthResp = { token: string; userID: string; username?: string; nickname?: string };

export default function LoginPage() {
  const navigate = useNavigate();
  const [mode, setMode] = useState<"login" | "register">("login");
  const [username, setUsername] = useState("demo");
  const [password, setPassword] = useState("demo123");
  const [nickname, setNickname] = useState("演示用户");
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<"info" | "success" | "error">("info");

  const submit = async () => {
    setMessageType("info");
    setMessage(mode === "login" ? "登录中..." : "注册中...");
    try {
      const path = mode === "login" ? "/auth/login" : "/auth/register";
      const body =
        mode === "login"
          ? { username, password }
          : { username, password, nickname };
      const out = await apiRequest<AuthResp>(path, {
        method: "POST",
        body: JSON.stringify(body)
      });
      setUserToken(out.token);
      localStorage.setItem("minimall_user_id", out.userID);
      localStorage.setItem("minimall_user_nickname", out.nickname || out.username || out.userID);
      setMessageType("success");
      setMessage(`${mode === "login" ? "登录" : "注册"}成功，欢迎 ${out.nickname || out.username}`);
      navigate("/");
    } catch (err) {
      setMessageType("error");
      setMessage(`${mode === "login" ? "登录" : "注册"}失败：${String(err)}`);
    }
  };

  return (
    <section>
      <h1>{mode === "login" ? "用户登录" : "用户注册"}</h1>
      <div className="card">
        <div className="actions">
          <button className={mode === "login" ? "primary" : ""} onClick={() => setMode("login")}>
            登录
          </button>
          <button className={mode === "register" ? "primary" : ""} onClick={() => setMode("register")}>
            注册
          </button>
        </div>
        <label>
          用户名
          <input value={username} onChange={(e) => setUsername(e.target.value)} />
        </label>
        <label>
          密码
          <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} />
        </label>
        {mode === "register" ? (
          <label>
            昵称
            <input value={nickname} onChange={(e) => setNickname(e.target.value)} />
          </label>
        ) : null}
        <button onClick={submit}>{mode === "login" ? "登录" : "注册并登录"}</button>
        <Feedback message={message} type={messageType} />
      </div>
      <div className="card">
        <h3>购物流程</h3>
        <p>1. 注册/登录后浏览首页商品，加入购物车或直接购买。</p>
        <p>2. 购物车提交订单，在「我的订单」或「个人中心」完成支付。</p>
        <p>3. 首页「限时秒杀」区可直接参与抢购。</p>
        <Link to="/">返回商城首页</Link>
      </div>
    </section>
  );
}
