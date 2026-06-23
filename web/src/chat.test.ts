import { describe, it, expect } from "vitest";
import { applyEvent, type ChatMessage } from "./chat";

const base: ChatMessage = {
  id: "1", room: "daily", sender: "alice", body: "hi",
  createdAt: "2026-06-23T00:00:00Z", deleted: false, reactions: {},
};

describe("applyEvent", () => {
  it("adds a created message (idempotent by id)", () => {
    const s1 = applyEvent([], { type: "message.created", data: base });
    expect(s1).toHaveLength(1);
    const s2 = applyEvent(s1, { type: "message.created", data: base });
    expect(s2).toHaveLength(1); // dedup by id
  });
  it("applies edit", () => {
    const s = applyEvent([base], { type: "message.edited", data: { ...base, body: "edited", editedAt: "2026-06-23T01:00:00Z" } });
    expect(s[0].body).toBe("edited");
  });
  it("marks deleted", () => {
    const s = applyEvent([base], { type: "message.deleted", data: { id: "1" } });
    expect(s[0].deleted).toBe(true);
  });
  it("ignores unknown event types", () => {
    const s = applyEvent([base], { type: "nope", data: {} });
    expect(s).toEqual([base]);
  });
});
