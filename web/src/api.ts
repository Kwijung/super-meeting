import { type ChatMessage, normalizeMessage } from "./chat";
import type { Recording } from "./recording";

const API_BASE = import.meta.env.VITE_API_BASE ?? "";
export const LIVEKIT_URL = import.meta.env.VITE_LIVEKIT_URL ?? "ws://localhost:7880";

async function requestJSON(path: string, method: string, body?: unknown): Promise<any> {
  const init: RequestInit = { method };
  if (body !== undefined) {
    init.headers = { "Content-Type": "application/json" };
    init.body = JSON.stringify(body);
  }
  const res = await fetch(`${API_BASE}${path}`, init);
  if (!res.ok) {
    throw new Error(`request failed: ${res.status}`);
  }
  if (res.status === 204) return undefined;
  return res.json();
}

function postJSON(path: string, body: unknown): Promise<any> {
  return requestJSON(path, "POST", body);
}

export async function login(username: string, password: string): Promise<string> {
  const data = await postJSON("/api/login", { username, password });
  return data.identity;
}

export async function getToken(room: string, identity: string): Promise<string> {
  const data = await postJSON(`/api/rooms/${encodeURIComponent(room)}/token`, { identity });
  return data.token;
}

// --- Chat API ---

export async function sendMessage(room: string, sender: string, body: string): Promise<ChatMessage> {
  const raw = await postJSON(`/api/rooms/${encodeURIComponent(room)}/messages`, { sender, body });
  return normalizeMessage(raw);
}

export async function listMessages(room: string, limit?: number): Promise<ChatMessage[]> {
  const qs = limit !== undefined ? `?limit=${encodeURIComponent(limit)}` : "";
  const raw = await requestJSON(`/api/rooms/${encodeURIComponent(room)}/messages${qs}`, "GET");
  return (raw as Record<string, unknown>[]).map(normalizeMessage);
}

export async function editMessage(id: string, sender: string, body: string): Promise<ChatMessage> {
  const raw = await requestJSON(`/api/messages/${encodeURIComponent(id)}`, "PATCH", { sender, body });
  return normalizeMessage(raw);
}

export async function deleteMessage(id: string, sender: string): Promise<void> {
  await requestJSON(`/api/messages/${encodeURIComponent(id)}`, "DELETE", { sender });
}

export async function toggleReaction(id: string, user: string, emoji: string): Promise<void> {
  await requestJSON(`/api/messages/${encodeURIComponent(id)}/reactions`, "PUT", { user, emoji });
}

// --- Recording API ---

export async function startRecording(room: string, sender: string): Promise<Recording> {
  return postJSON(`/api/rooms/${encodeURIComponent(room)}/recording/start`, { sender });
}

export async function stopRecording(room: string, sender: string): Promise<void> {
  await requestJSON(`/api/rooms/${encodeURIComponent(room)}/recording/stop`, "POST", { sender });
}

export async function listRecordings(room: string): Promise<Recording[]> {
  return requestJSON(`/api/rooms/${encodeURIComponent(room)}/recordings`, "GET");
}

export async function getPlaybackURL(id: string): Promise<string> {
  const data = await requestJSON(`/api/recordings/${encodeURIComponent(id)}/playback`, "GET");
  return (data as { url: string }).url;
}

// --- Meetings API ---

export type Meeting = { id: string; createdBy: string; title?: string; createdAt?: string };

export async function createMeeting(host: string, title?: string): Promise<Meeting> {
  return postJSON("/api/meetings", { host, title: title ?? "" });
}

export async function getMeeting(id: string): Promise<Meeting> {
  return requestJSON(`/api/meetings/${encodeURIComponent(id)}`, "GET");
}

export async function listMeetings(host: string): Promise<Meeting[]> {
  return requestJSON(`/api/meetings?host=${encodeURIComponent(host)}`, "GET");
}

export async function meetingToken(id: string, identity: string): Promise<string> {
  const d = await postJSON(`/api/meetings/${encodeURIComponent(id)}/token`, { identity });
  return d.token;
}

export async function guestToken(id: string, name: string): Promise<string> {
  const d = await postJSON(`/api/meetings/${encodeURIComponent(id)}/guest-token`, { name });
  return d.token;
}
