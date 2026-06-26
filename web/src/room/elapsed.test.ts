import { describe, it, expect } from "vitest";
import { formatElapsed } from "./elapsed";

describe("formatElapsed", () => {
  it("formats under an hour as m:ss", () => {
    expect(formatElapsed(0)).toBe("0:00");
    expect(formatElapsed(65)).toBe("1:05");
    expect(formatElapsed(599)).toBe("9:59");
  });
  it("formats an hour or more as h:mm:ss", () => {
    expect(formatElapsed(3725)).toBe("1:02:05");
  });
  it("clamps negatives to 0:00", () => {
    expect(formatElapsed(-5)).toBe("0:00");
  });
});
