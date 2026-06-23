import { describe, it, expect, vi, beforeEach } from "vitest";
import { login, getToken } from "./api";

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
