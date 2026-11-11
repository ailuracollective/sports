import { describe, expect, it } from "vite-plus/test";

import { needsAttention } from "./ruleset-status";

describe("needsAttention", () => {
  it("sends draft and validated revisions to the work surface", () => {
    expect(needsAttention("draft")).toBe(true);
    expect(needsAttention("validated")).toBe(true);
  });

  it("keeps published and superseded revisions on the ruleset", () => {
    expect(needsAttention("published")).toBe(false);
    expect(needsAttention("superseded")).toBe(false);
    expect(needsAttention(undefined)).toBe(false);
  });
});
