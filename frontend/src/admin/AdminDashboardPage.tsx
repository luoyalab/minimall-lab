import { useEffect, useState } from "react";
import { adminRequest } from "../lib/api";

export default function AdminDashboardPage() {
  const [overview, setOverview] = useState<Record<string, unknown>>({});
  const [error, setError] = useState("");

  useEffect(() => {
    adminRequest<Record<string, unknown>>("/admin/overview")
      .then(setOverview)
      .catch((e) => setError(String(e)));
  }, []);

  return (
    <div className="card">
      <h2>运营总览</h2>
      {error ? <p>加载失败：{error}</p> : <pre>{JSON.stringify(overview, null, 2)}</pre>}
    </div>
  );
}
