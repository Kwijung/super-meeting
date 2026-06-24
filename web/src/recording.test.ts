import { describe, it, expect } from "vitest";
import { applyRecordingEvent, type RecordingState } from "./recording";

const emptyState: RecordingState = {
  isRecording: false,
  currentRecordingId: null,
  startedBy: null,
  refreshSignal: 0,
};

describe("applyRecordingEvent", () => {
  it("recording.started sets isRecording=true and captures who started it", () => {
    const s = applyRecordingEvent(emptyState, {
      type: "recording.started",
      data: {
        id: "rec-1",
        room: "daily",
        status: "recording",
        startedBy: "alice",
        startedAt: "2026-06-24T00:00:00Z",
      },
    });
    expect(s.isRecording).toBe(true);
    expect(s.startedBy).toBe("alice");
    expect(s.currentRecordingId).toBe("rec-1");
    expect(s.refreshSignal).toBe(0); // no refresh on start
  });

  it("recording.ready sets isRecording=false and bumps refreshSignal", () => {
    const active: RecordingState = {
      isRecording: true,
      currentRecordingId: "rec-1",
      startedBy: "alice",
      refreshSignal: 0,
    };
    const s = applyRecordingEvent(active, {
      type: "recording.ready",
      data: { id: "rec-1" },
    });
    expect(s.isRecording).toBe(false);
    expect(s.refreshSignal).toBe(1); // bumped — signals list refresh
    expect(s.currentRecordingId).toBeNull();
  });

  it("recording.ready exposes the ready recording id via the event data", () => {
    const s = applyRecordingEvent(emptyState, {
      type: "recording.ready",
      data: { id: "rec-42" },
    });
    // refreshSignal bumped to signal list refresh; lastReadyId captures which id became ready
    expect(s.refreshSignal).toBe(1);
    expect(s.lastReadyId).toBe("rec-42");
  });

  it("unrelated types (message.*, reaction.*) leave state unchanged", () => {
    const s1 = applyRecordingEvent(emptyState, { type: "message.created", data: { id: "m1" } });
    expect(s1).toBe(emptyState); // reference-equal (no copy)

    const s2 = applyRecordingEvent(emptyState, { type: "reaction.changed", data: { id: "m1" } });
    expect(s2).toBe(emptyState);
  });

  it("completely unknown types leave state unchanged", () => {
    const s = applyRecordingEvent(emptyState, { type: "nope", data: {} });
    expect(s).toBe(emptyState);
  });

  it("malformed events leave state unchanged", () => {
    expect(applyRecordingEvent(emptyState, null)).toBe(emptyState);
    expect(applyRecordingEvent(emptyState, undefined)).toBe(emptyState);
    expect(applyRecordingEvent(emptyState, "bad")).toBe(emptyState);
    expect(applyRecordingEvent(emptyState, { type: 42, data: {} })).toBe(emptyState);
  });

  it("multiple recording.ready events keep bumping refreshSignal", () => {
    let s = emptyState;
    s = applyRecordingEvent(s, { type: "recording.ready", data: { id: "rec-1" } });
    expect(s.refreshSignal).toBe(1);
    s = applyRecordingEvent(s, { type: "recording.ready", data: { id: "rec-2" } });
    expect(s.refreshSignal).toBe(2);
    expect(s.lastReadyId).toBe("rec-2");
  });
});
