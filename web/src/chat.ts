/**
 * chat.ts – ChatMessage type and pure event reducer for data-channel events.
 *
 * Wire format note: the Go server's MessageDTO has no json struct tags, so it
 * serialises as PascalCase (ID, Room, Sender, Body, CreatedAt, EditedAt,
 * Deleted, Reactions). The API helper functions in api.ts normalise those to
 * the camelCase fields defined here before handing them to callers.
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
 * applyEvent folds a single data-channel event into the current chat state.
 * It is a pure function – it never mutates the input array or its elements.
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
      const msg = data as ChatMessage;
      if (state.some((m) => m.id === msg.id)) return state; // dedup
      return [...state, msg];
    }
    case "message.edited": {
      const msg = data as ChatMessage;
      return state.map((m) =>
        m.id === msg.id ? { ...m, body: msg.body, editedAt: msg.editedAt } : m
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

/**
 * fromServerDTO converts a raw server MessageDTO (PascalCase JSON) to a
 * ChatMessage with camelCase fields. Used by api.ts after fetch responses.
 */
export function fromServerDTO(raw: Record<string, unknown>): ChatMessage {
  return {
    id: raw["ID"] as string,
    room: raw["Room"] as string,
    sender: raw["Sender"] as string,
    body: raw["Body"] as string,
    createdAt: raw["CreatedAt"] as string,
    editedAt: raw["EditedAt"] as string | undefined,
    deleted: (raw["Deleted"] as boolean) ?? false,
    reactions: (raw["Reactions"] as Record<string, string[]>) ?? {},
  };
}
