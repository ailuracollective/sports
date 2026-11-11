import { describe, expect, it, vi } from "vite-plus/test";

import type { Collection } from "./jsonapi";
import { allPages, lastPage, listPath, pageOf, totalOf, type ListQuery } from "./list";

describe("listPath", () => {
  it("adds paging, sort and filters", () => {
    expect(
      listPath("/api/admin/users", {
        page: 2,
        size: 25,
        sort: "-created_at",
        filter: { name: "Ada" },
      }),
    ).toBe(
      "/api/admin/users?page%5Bnumber%5D=2&page%5Bsize%5D=25&sort=-created_at&filter%5Bname%5D=Ada",
    );
  });

  it("skips empty filters and returns the base path alone", () => {
    expect(listPath("/api/admin/roles", { filter: { name: "  " } })).toBe("/api/admin/roles");
    expect(listPath("/api/admin/roles")).toBe("/api/admin/roles");
  });
});

describe("page links", () => {
  it("reads the page number from a link", () => {
    expect(pageOf("/api/admin/users?page[number]=3&page[size]=10")).toBe(3);
    expect(pageOf(undefined)).toBeUndefined();
  });

  it("reports the last page and the total", () => {
    const collection: Collection<unknown> = {
      data: [],
      links: { last: "/api/admin/users?page[number]=7" },
      meta: { total: 61 },
    };
    expect(lastPage(collection)).toBe(7);
    expect(lastPage({ data: [] }, 4)).toBe(4);
    expect(totalOf(collection)).toBe(61);
    expect(totalOf({ data: [] })).toBeUndefined();
  });
});

describe("allPages", () => {
  it("follows next links until the last page", async () => {
    const fetchPage = vi.fn(async (query: ListQuery) => {
      const page = query.page ?? 1;
      return {
        data: [{ type: "things", id: String(page), attributes: {} }],
        links: page < 3 ? { next: `/api/things?page[number]=${page + 1}&page[size]=100` } : {},
      };
    });

    const result = await allPages(fetchPage);

    expect(result.data.map((row) => row.id)).toEqual(["1", "2", "3"]);
    expect(fetchPage).toHaveBeenCalledTimes(3);
    expect(fetchPage).toHaveBeenCalledWith({ page: 1, size: 100 });
  });

  it("stops when a link points back to a page already read", async () => {
    const fetchPage = vi.fn(async () => ({
      data: [{ type: "things", id: "1", attributes: {} }],
      links: { next: "/api/things?page[number]=1" },
    }));

    const result = await allPages(fetchPage);

    expect(result.data).toHaveLength(1);
    expect(fetchPage).toHaveBeenCalledTimes(1);
  });
});
