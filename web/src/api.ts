const API_BASE = import.meta.env.VITE_API_BASE ?? "http://localhost:8080";
export const LIVEKIT_URL = import.meta.env.VITE_LIVEKIT_URL ?? "ws://localhost:7880";

async function postJSON(path: string, body: unknown): Promise<any> {
  const res = await fetch(`${API_BASE}${path}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    throw new Error(`request failed: ${res.status}`);
  }
  return res.json();
}

export async function login(username: string, password: string): Promise<string> {
  const data = await postJSON("/api/login", { username, password });
  return data.identity;
}

export async function getToken(room: string, identity: string): Promise<string> {
  const data = await postJSON(`/api/rooms/${encodeURIComponent(room)}/token`, { identity });
  return data.token;
}
