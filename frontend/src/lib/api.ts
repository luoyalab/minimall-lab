const BASE_URL = (import.meta.env.VITE_API_BASE_URL as string) || "http://localhost:18000";

export function getUserToken(): string {
  return localStorage.getItem("minimall_user_token") || "";
}

export function setUserToken(token: string): void {
  localStorage.setItem("minimall_user_token", token);
}

export function hasUserToken(): boolean {
  return Boolean(getUserToken());
}

export function getAdminToken(): string {
  return localStorage.getItem("minimall_admin_token") || "";
}

export function setAdminToken(token: string): void {
  localStorage.setItem("minimall_admin_token", token);
}

export function clearAdminToken(): void {
  localStorage.removeItem("minimall_admin_token");
}

/** @deprecated legacy key login; prefer admin token from /admin/auth/login */
export function getAdminKey(): string {
  return localStorage.getItem("minimall_admin_key") || "";
}

export function setAdminKey(value: string): void {
  localStorage.setItem("minimall_admin_key", value);
}

export function clearAdminKey(): void {
  localStorage.removeItem("minimall_admin_key");
}

export function hasAdminAuth(): boolean {
  return Boolean(getAdminToken() || getAdminKey());
}

export function clearAdminAuth(): void {
  clearAdminToken();
  clearAdminKey();
}

export async function apiRequest<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(init?.headers || {})
    }
  });
  if (!res.ok) {
    const text = await res.text();
    throw new Error(text || `HTTP ${res.status}`);
  }
  return (await res.json()) as T;
}

export async function authedRequest<T>(path: string, init?: RequestInit): Promise<T> {
  const token = getUserToken();
  return apiRequest<T>(path, {
    ...init,
    headers: {
      Authorization: `Bearer ${token}`,
      ...(init?.headers || {})
    }
  });
}

export async function adminRequest<T>(path: string, init?: RequestInit): Promise<T> {
  const token = getAdminToken();
  const key = getAdminKey();
  if (!token && !key) {
    throw new Error("admin session missing, please login at /admin-login");
  }
  const headers: Record<string, string> = { ...(init?.headers as Record<string, string>) };
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  } else if (key) {
    headers["X-Admin-Key"] = key;
  }
  return apiRequest<T>(path, {
    ...init,
    headers
  });
}
