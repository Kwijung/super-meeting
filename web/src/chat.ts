/**
 * chat.ts – ChatMessage type and pure event reducer for data-channel events.
 *
 * Wire format: the Go server's MessageDTO now has camelCase json struct tags,
 * so the wire shape matches ChatMessage directly. No PascalCase mapping needed.
 * The only normalization needed is editedAt: null → undefined.
 */

export type ChatMessage = {
  id: string;
  room: string;
  sender: string;
  body: string;
  createdAt: string;
  editedAt?: string;
  deleted: boolean;
  reactions: Record<string, string[]>;
};

/**
 * normalizeMessage converts a raw camelCase server object to ChatMessage,
 * handling the editedAt null → undefined normalization.
 */
export function normalizeMessage(raw: Record<string, unknown>): ChatMessage {
  return {
    id: raw["id"] as string,
    room: raw["room"] as string,
    sender: raw["sender"] as string,
    body: raw["body"] as string,
    createdAt: raw["createdAt"] as string,
    editedAt: (raw["editedAt"] as string | null | undefined) ?? undefined,
    deleted: (raw["deleted"] as boolean) ?? false,
    reactions: (raw["reactions"] as Record<string, string[]>) ?? {},
  };
}

/**
 * applyEvent folds a single data-channel event into the current chat state.
 * It is a pure function – it never mutates the input array or its elements.
 *
 * The server now emits camelCase wire format matching ChatMessage directly,
 * so event data fields are used without any key mapping.
 *
 * Supported event types:
 *   message.created  – appends the message (idempotent: dedup by id)
 *   message.edited   – replaces body + editedAt for the matching message
 *   message.deleted  – marks the matching message as deleted: true
 *   reaction.changed – replaces the reactions map for the matching message
 *   <any other>      – returns state unchanged
 */
export function applyEvent(state: ChatMessage[], event: unknown): ChatMessage[] {
  if (!event || typeof event !== "object") return state;
  const { type, data } = event as { type?: string; data?: unknown };
  if (typeof type !== "string" || !data || typeof data !== "object") return state;

  switch (type) {
    case "message.created": {
      const d = data as Record<string, unknown>;
      const msg: ChatMessage = {
        id: d["id"] as string,
        room: d["room"] as string,
        sender: d["sender"] as string,
        body: d["body"] as string,
        createdAt: d["createdAt"] as string,
        editedAt: (d["editedAt"] as string | null | undefined) ?? undefined,
        deleted: (d["deleted"] as boolean) ?? false,
        reactions: (d["reactions"] as Record<string, string[]>) ?? {},
      };
      if (state.some((m) => m.id === msg.id)) return state; // dedup
      return [...state, msg];
    }
    case "message.edited": {
      const d = data as Record<string, unknown>;
      const id = d["id"] as string;
      const body = d["body"] as string;
      const editedAt = (d["editedAt"] as string | null | undefined) ?? undefined;
      return state.map((m) =>
        m.id === id ? { ...m, body, editedAt } : m
      );
    }
    case "message.deleted": {
      const { id } = data as { id: string };
      return state.map((m) => (m.id === id ? { ...m, deleted: true } : m));
    }
    case "reaction.changed": {
      const { id, reactions } = data as { id: string; reactions: Record<string, string[]> };
      return state.map((m) => (m.id === id ? { ...m, reactions } : m));
    }
    default:
      return state;
  }
}
