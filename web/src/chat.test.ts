import { describe, it, expect } from "vitest";
import { applyEvent, type ChatMessage } from "./chat";

const base: ChatMessage = {
  id: "1", room: "daily", sender: "alice", body: "hi",
  createdAt: "2026-06-23T00:00:00Z", deleted: false, reactions: {},
};

describe("applyEvent", () => {
  it("adds a created message (idempotent by id)", () => {
    // data uses real camelCase wire shape as emitted by the Go server
    const s1 = applyEvent([], { type: "message.created", data: base });
    expect(s1).toHaveLength(1);
    const s2 = applyEvent(s1, { type: "message.created", data: base });
    expect(s2).toHaveLength(1); // dedup by id
  });

  it("created message id is correctly populated from wire shape", () => {
    // Regression: before the fix, applyEvent used PascalCase data and id was undefined
    const s = applyEvent([], { type: "message.created", data: base });
    expect(s[0].id).toBe("1");
    expect(s[0].sender).toBe("alice");
  });

  it("applies edit", () => {
    const s = applyEvent([base], {
      type: "message.edited",
      data: { id: "1", room: "daily", sender: "alice", body: "edited", createdAt: "2026-06-23T00:00:00Z", editedAt: "2026-06-23T01:00:00Z", deleted: false, reactions: {} },
    });
    expect(s[0].body).toBe("edited");
    expect(s[0].editedAt).toBe("2026-06-23T01:00:00Z");
  });

  it("marks deleted", () => {
    const s = applyEvent([base], { type: "message.deleted", data: { id: "1" } });
    expect(s[0].deleted).toBe(true);
  });

  it("reaction.changed updates reactions map", () => {
    const s = applyEvent([base], {
      type: "reaction.changed",
      data: { id: "1", reactions: { "👍": ["alice", "bob"] } },
    });
    expect(s[0].reactions).toEqual({ "👍": ["alice", "bob"] });
    // other fields unchanged
    expect(s[0].body).toBe("hi");
    expect(s[0].id).toBe("1");
  });

  it("reaction.changed on unknown id leaves state unchanged", () => {
    const s = applyEvent([base], {
      type: "reaction.changed",
      data: { id: "999", reactions: { "👍": ["alice"] } },
    });
    expect(s[0].reactions).toEqual({});
  });

  it("ignores unknown event types", () => {
    const s = applyEvent([base], { type: "nope", data: {} });
    expect(s).toEqual([base]);
  });

  it("editedAt null from server normalizes to undefined", () => {
    // Server with omitempty omits editedAt, but if it sends null it should still work
    const s = applyEvent([base], {
      type: "message.edited",
      data: { id: "1", body: "updated", editedAt: null },
    });
    expect(s[0].editedAt).toBeUndefined();
  });
});
