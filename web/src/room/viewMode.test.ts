import { describe, it, expect } from "vitest";
import { effectiveViewMode } from "./viewMode";

describe("effectiveViewMode", () => {
  it("returns user choice when no screen share", () => {
    expect(effectiveViewMode("gallery", false)).toBe("gallery");
    expect(effectiveViewMode("speaker", false)).toBe("speaker");
  });
  it("forces speaker when a screen share is present", () => {
    expect(effectiveViewMode("gallery", true)).toBe("speaker");
    expect(effectiveViewMode("speaker", true)).toBe("speaker");
  });
});
