import { useNavigate, useRouterState, useSearch } from "@tanstack/react-router";
import { z } from "zod";

import { PAGE_SIZES, type ListQuery, type PageSize } from "@/lib/api/list";

/**
 * One search shape for every collection. Unknown keys are dropped, values are
 * normalized, and the URL stays readable: `?q=pérez&page=2&sort=name`.
 */
export const listSearchSchema = z.object({
  q: z.string().trim().min(1).max(200).optional().catch(undefined),
  document: z.string().trim().min(1).max(200).optional().catch(undefined),
  page: z.coerce.number().int().min(1).optional().catch(undefined),
  size: z.coerce
    .number()
    .int()
    .refine((value) => PAGE_SIZES.includes(value as PageSize))
    .optional()
    .catch(undefined),
  sort: z.string().max(40).optional().catch(undefined),
  code: z.string().trim().min(1).max(60).optional().catch(undefined),
  email: z.string().trim().min(1).max(200).optional().catch(undefined),
  season: z.string().max(80).optional().catch(undefined),
  status: z.string().max(20).optional().catch(undefined),
  institution: z.string().max(80).optional().catch(undefined),
  team: z.string().max(80).optional().catch(undefined),
  affiliation: z.string().max(20).optional().catch(undefined),
  roster: z.string().max(20).optional().catch(undefined),
  tab: z.string().max(40).optional().catch(undefined),
});

export type ListSearch = z.infer<typeof listSearchSchema>;

export function parseListSearch(search: Record<string, unknown>): ListSearch {
  return listSearchSchema.parse(search);
}

type Options = {
  /** Default sort when the URL does not carry one. */
  sort?: string;
  /** URL key -> API filter field. `q` is mapped through `searchField`. */
  filterFields?: Record<string, string>;
  /** API filter field that receives `q`. Defaults to `name`. */
  searchField?: string;
};

/**
 * Page, size, sort and filters of a collection, kept in the URL so a filtered
 * view can be shared and the back button restores it. Changing any filter
 * returns to page one.
 */
export function useListSearch(options: Options = {}) {
  const search = useSearch({ strict: false }) as ListSearch;
  const navigate = useNavigate();
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  const filterFields = options.filterFields ?? {};
  const searchField = options.searchField ?? "name";

  const page = search.page ?? 1;
  const size = (search.size ?? 10) as PageSize;
  const sort = search.sort ?? options.sort;

  const filters: Record<string, string> = {};
  if (search.q) filters[searchField] = search.q;
  for (const [urlKey, apiField] of Object.entries(filterFields)) {
    const value = search[urlKey as keyof ListSearch];
    if (typeof value === "string" && value) filters[apiField] = value;
  }

  const query: ListQuery = { page, size, sort, filter: filters };
  const hasFilters =
    Boolean(search.q) ||
    Object.keys(filterFields).some((urlKey) => Boolean(search[urlKey as keyof ListSearch]));

  function update(patch: Partial<ListSearch>, resetPage = true) {
    void navigate({
      to: pathname as "/",
      replace: true,
      resetScroll: false,
      search: (current: Record<string, unknown>) => {
        const next: Record<string, unknown> = { ...current, ...patch };
        if (resetPage && patch.page === undefined) delete next.page;
        for (const [key, value] of Object.entries(next)) {
          if (value === undefined || value === "" || value === null) delete next[key];
        }
        return next;
      },
    });
  }

  function setFilter(apiField: string, value: string) {
    if (apiField === searchField) {
      update({ q: value || undefined });
      return;
    }
    const urlKey = Object.entries(filterFields).find(([, field]) => field === apiField)?.[0];
    if (urlKey) update({ [urlKey]: value || undefined });
  }

  return {
    query,
    page,
    size,
    sort,
    q: search.q ?? "",
    filters,
    hasFilters,
    setPage: (next: number) => update({ page: next === 1 ? undefined : next }, false),
    setSize(next: PageSize) {
      update({ size: next === 10 ? undefined : next });
    },
    setSort(next: string | undefined) {
      update({ sort: next === options.sort ? undefined : next });
    },
    setSearch: (value: string) => update({ q: value || undefined }),
    setFilter,
    setParam(key: keyof ListSearch, value: string | undefined) {
      update({ [key]: value || undefined });
    },
    clearFilters: () => {
      const cleared: Partial<ListSearch> = { q: undefined, page: undefined, sort: undefined };
      for (const urlKey of Object.keys(filterFields)) {
        cleared[urlKey as keyof ListSearch] = undefined;
      }
      update(cleared);
    },
  };
}

export type ListSearchState = ReturnType<typeof useListSearch>;
