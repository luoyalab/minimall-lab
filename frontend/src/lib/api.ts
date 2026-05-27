const BASE_URL = (import.meta.env.VITE_API_BASE_URL as string) || "http://localhost:18000";

export function getUserToken(): string {
  return localStorage.getItem("minimall_user_token") || "";
}

export function setUserToken(token: string): void {
  localStorage.setItem("minimall_user_token", token);
}

export function getAdminKey(): string {
  return localStorage.getItem("minimall_admin_key") || "minimall-admin-key";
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
  return apiRequest<T>(path, {
    ...init,
    headers: {
      "X-Admin-Key": getAdminKey(),
      ...(init?.headers || {})
    }
  });
}
