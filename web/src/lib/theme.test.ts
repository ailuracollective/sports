import { describe, expect, it } from "vite-plus/test";

import { pickTheme } from "./theme";

describe("pickTheme", () => {
  it("prefers a stored choice over the system", () => {
    expect(pickTheme("light", true)).toBe("light");
    expect(pickTheme("dark", false)).toBe("dark");
  });

  it("falls back to the system preference", () => {
    expect(pickTheme(null, true)).toBe("dark");
    expect(pickTheme(null, false)).toBe("light");
    expect(pickTheme("sepia", false)).toBe("light");
  });
});
