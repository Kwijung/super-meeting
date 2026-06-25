import { describe, it, expect } from "vitest";
import { applyWhiteboardEvent, strokeEvent, clearEvent, eraseEvent, snapshotEvent, WB_COLORS } from "./whiteboard";

const stroke = (id: string) => ({ id, type: "stroke" as const, color: "#2563EB", width: 3, points: [{ x: 0.1, y: 0.2 }, { x: 0.3, y: 0.4 }] });

describe("whiteboard applyWhiteboardEvent", () => {
  it("appends a stroke", () => {
    const s = applyWhiteboardEvent([], strokeEvent(stroke("a")));
    expect(s).toHaveLength(1); expect(s[0].id).toBe("a");
  });
  it("dedups by id", () => {
    const s1 = applyWhiteboardEvent([], strokeEvent(stroke("a")));
    expect(applyWhiteboardEvent(s1, strokeEvent(stroke("a")))).toHaveLength(1);
  });
  it("clear empties the board", () => {
    const s1 = applyWhiteboardEvent([], strokeEvent(stroke("a")));
    expect(applyWhiteboardEvent(s1, clearEvent())).toEqual([]);
  });
  it("erase removes by id", () => {
    let s = applyWhiteboardEvent([], strokeEvent(stroke("a")));
    s = applyWhiteboardEvent(s, strokeEvent(stroke("b")));
    s = applyWhiteboardEvent(s, eraseEvent("a"));
    expect(s.map((e) => e.id)).toEqual(["b"]);
  });
  it("snapshot replaces state", () => {
    const s1 = applyWhiteboardEvent([], strokeEvent(stroke("old")));
    const s2 = applyWhiteboardEvent(s1, snapshotEvent([stroke("x"), stroke("y")]));
    expect(s2.map((e) => e.id)).toEqual(["x", "y"]);
  });
  it("rejects stroke color outside whitelist", () => {
    expect(applyWhiteboardEvent([], strokeEvent({ ...stroke("z"), color: "#123456" }))).toEqual([]);
  });
  it("rejects malformed element (bad points)", () => {
    const bad = { id: "z", type: "stroke", color: "#2563EB", width: 3, points: [{ x: "a", y: 1 }] };
    expect(applyWhiteboardEvent([], { type: "whiteboard.stroke", data: { element: bad } })).toEqual([]);
  });
  it("ignores non-whiteboard events", () => {
    expect(applyWhiteboardEvent([], { type: "message.created", data: { id: "m" } })).toEqual([]);
  });
  it("ignores malformed payloads", () => {
    expect(applyWhiteboardEvent([], null)).toEqual([]);
    expect(applyWhiteboardEvent([], { type: "whiteboard.stroke" })).toEqual([]);
  });
  it("snapshot.request causes no state change (same ref)", () => {
    const s1 = applyWhiteboardEvent([], strokeEvent(stroke("a")));
    expect(applyWhiteboardEvent(s1, { type: "whiteboard.snapshot.request", data: {} })).toBe(s1);
  });
  it("has 6 colors", () => { expect(WB_COLORS).toHaveLength(6); });
});
