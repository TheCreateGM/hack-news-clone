const API_BASE = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080";

export async function apiGet(path: string) {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 15000);
  const res = await fetch(`${API_BASE}${path}`, { signal: controller.signal, headers: { "Accept": "application/json" } });
  clearTimeout(timeout);
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json();
}
