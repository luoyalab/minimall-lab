const BASE_URL = (import.meta.env.VITE_API_BASE_URL as string) || "http://localhost:18000";

export class AuthError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "AuthError";
  }
}

export function getUserToken(): string {
  return localStorage.getItem("minimall_user_token") || "";
}

export function setUserToken(token: string): void {
  localStorage.setItem("minimall_user_token", token);
}

export function clearUserSession(): void {
  localStorage.removeItem("minimall_user_token");
  localStorage.removeItem("minimall_user_id");
  localStorage.removeItem("minimall_user_nickname");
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

function parseErrorMessage(text: string): string {
  try {
    const body = JSON.parse(text) as { error?: string };
    if (body.error) {
      return body.error;
    }
  } catch {
    // keep raw text
  }
  return text;
}

function isUnauthorized(status: number, message: string): boolean {
  if (status === 401) {
    return true;
  }
  const lower = message.toLowerCase();
  return lower.includes("invalid token") || lower.includes("missing bearer token");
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
    const message = parseErrorMessage(text || `HTTP ${res.status}`);
    throw new Error(message || `HTTP ${res.status}`);
  }
  return (await res.json()) as T;
}

export async function authedRequest<T>(path: string, init?: RequestInit): Promise<T> {
  const token = getUserToken();
  if (!token) {
    throw new AuthError("请先登录");
  }
  const res = await fetch(`${BASE_URL}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${token}`,
      ...(init?.headers || {})
    }
  });
  if (!res.ok) {
    const text = await res.text();
    const message = parseErrorMessage(text || `HTTP ${res.status}`);
    if (isUnauthorized(res.status, message)) {
      clearUserSession();
      throw new AuthError("登录已过期，请重新登录");
    }
    throw new Error(message || `HTTP ${res.status}`);
  }
  return (await res.json()) as T;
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
  const res = await fetch(`${BASE_URL}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...headers
    }
  });
  if (!res.ok) {
    const text = await res.text();
    const message = parseErrorMessage(text || `HTTP ${res.status}`);
    if (isUnauthorized(res.status, message)) {
      clearAdminAuth();
      throw new AuthError("管理员登录已过期，请重新登录");
    }
    throw new Error(message || `HTTP ${res.status}`);
  }
  return (await res.json()) as T;
}
