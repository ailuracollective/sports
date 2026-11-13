import { describe, expect, it } from "vite-plus/test";

import { parseListSearch } from "./list-search";

describe("list search", () => {
  it("normalizes page, size and filters from the URL", () => {
    expect(
      parseListSearch({
        q: "  pérez ",
        page: "2",
        size: "25",
        sort: "name",
        season: "season-1",
        status: "false",
      }),
    ).toEqual({
      q: "pérez",
      page: 2,
      size: 25,
      sort: "name",
      season: "season-1",
      status: "false",
    });
  });

  it("drops an unsupported page size and an empty search", () => {
    const parsed = parseListSearch({ q: "", page: "0", size: "7" });
    expect(parsed.q).toBeUndefined();
    expect(parsed.page).toBeUndefined();
    expect(parsed.size).toBeUndefined();
  });

  it("keeps unknown keys out of the typed search", () => {
    expect(parseListSearch({ unexpected: "value", affiliation: "none" })).toEqual({
      affiliation: "none",
    });
  });
});
