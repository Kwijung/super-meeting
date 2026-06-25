import { describe, it, expect } from "vitest";
import { REACTION_EMOJIS, buildReaction, parseReaction } from "./reactions";

describe("reactions", () => {
  it("buildReaction shapes a reaction event", () => {
    expect(buildReaction("👍", "alice")).toEqual({ type: "reaction", data: { emoji: "👍", sender: "alice" } });
  });
  it("parseReaction accepts a valid reaction", () => {
    expect(parseReaction({ type: "reaction", data: { emoji: "❤️", sender: "bob" } })).toEqual({ emoji: "❤️", sender: "bob" });
  });
  it("parseReaction rejects emoji outside the whitelist", () => {
    expect(parseReaction({ type: "reaction", data: { emoji: "💩", sender: "bob" } })).toBeNull();
  });
  it("parseReaction ignores non-reaction event types", () => {
    expect(parseReaction({ type: "message.created", data: { emoji: "👍", sender: "bob" } })).toBeNull();
    expect(parseReaction({ type: "recording.started", data: {} })).toBeNull();
  });
  it("parseReaction ignores malformed payloads", () => {
    expect(parseReaction(null)).toBeNull();
    expect(parseReaction("nope")).toBeNull();
    expect(parseReaction({ type: "reaction" })).toBeNull();
    expect(parseReaction({ type: "reaction", data: { emoji: "👍" } })).toBeNull();
    expect(parseReaction({ type: "reaction", data: { emoji: 5, sender: "x" } })).toBeNull();
  });
  it("whitelist has the 6 expected emojis", () => {
    expect(REACTION_EMOJIS).toEqual(["👍", "❤️", "😂", "🎉", "😮", "👏"]);
  });
});
