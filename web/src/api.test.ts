import { describe, it, expect, vi, beforeEach } from "vitest";
import { login, getToken, createMeeting, getMeeting, guestToken } from "./api";

beforeEach(() => {
  vi.restoreAllMocks();
});

describe("login", () => {
  it("returns identity on 200", async () => {
    vi.stubGlobal("fetch", vi.fn(async () =>
      new Response(JSON.stringify({ identity: "alice" }), { status: 200 })
    ));
    await expect(login("alice", "pw")).resolves.toBe("alice");
  });

  it("throws on 401", async () => {
    vi.stubGlobal("fetch", vi.fn(async () =>
      new Response(JSON.stringify({ error: "invalid" }), { status: 401 })
    ));
    await expect(login("alice", "bad")).rejects.toThrow();
  });
});

describe("getToken", () => {
  it("returns jwt on 200", async () => {
    vi.stubGlobal("fetch", vi.fn(async () =>
      new Response(JSON.stringify({ token: "jwt-xyz" }), { status: 200 })
    ));
    await expect(getToken("room-a", "alice")).resolves.toBe("jwt-xyz");
  });
});

describe("meetings", () => {
  it("createMeeting returns meeting", async () => {
    vi.stubGlobal("fetch", vi.fn(async () =>
      new Response(JSON.stringify({ id: "abc-defg-hij", createdBy: "alice", title: "주간" }), { status: 201 })));
    await expect(createMeeting("alice", "주간")).resolves.toMatchObject({ id: "abc-defg-hij" });
  });
  it("guestToken returns token", async () => {
    vi.stubGlobal("fetch", vi.fn(async () =>
      new Response(JSON.stringify({ token: "jwt-xyz" }), { status: 200 })));
    await expect(guestToken("abc-defg-hij", "bob")).resolves.toBe("jwt-xyz");
  });
  it("getMeeting throws on 404", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => new Response("{}", { status: 404 })));
    await expect(getMeeting("nope")).rejects.toThrow();
  });
});
