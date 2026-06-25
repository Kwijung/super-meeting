export const REACTION_EMOJIS = ["👍", "❤️", "😂", "🎉", "😮", "👏"] as const;

export type ReactionEvent = {
  type: "reaction";
  data: { emoji: string; sender: string };
};

export function buildReaction(emoji: string, sender: string): ReactionEvent {
  return { type: "reaction", data: { emoji, sender } };
}

/** Returns the reaction payload if `raw` is a valid reaction event, else null. */
export function parseReaction(raw: unknown): { emoji: string; sender: string } | null {
  if (!raw || typeof raw !== "object") return null;
  const { type, data } = raw as { type?: unknown; data?: unknown };
  if (type !== "reaction" || !data || typeof data !== "object") return null;
  const { emoji, sender } = data as { emoji?: unknown; sender?: unknown };
  if (typeof emoji !== "string" || typeof sender !== "string") return null;
  if (!(REACTION_EMOJIS as readonly string[]).includes(emoji)) return null;
  return { emoji, sender };
}
