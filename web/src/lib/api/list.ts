import type { Collection } from "./jsonapi";

/** Page sizes the API accepts; a fixed set keeps payloads and links predictable. */
export const PAGE_SIZES = [10, 25, 50, 100] as const;

export type PageSize = (typeof PAGE_SIZES)[number];

/** Query accepted by every collection endpoint: pagination, sort and filters. */
export type ListQuery = {
  page?: number;
  size?: PageSize;
  sort?: string;
  filter?: Record<string, string>;
};

/** Appends only the list parameters that carry a value. */
export function listPath(base: string, query: ListQuery = {}): string {
  const params = new URLSearchParams();
  if (query.page !== undefined) params.set("page[number]", String(query.page));
  if (query.size !== undefined) params.set("page[size]", String(query.size));
  if (query.sort) params.set("sort", query.sort);
  for (const [field, value] of Object.entries(query.filter ?? {})) {
    const trimmed = value.trim();
    if (trimmed) params.set(`filter[${field}]`, trimmed);
  }
  const search = params.toString();
  return search ? `${base}?${search}` : base;
}

/** Page number carried by a pagination link, or undefined when absent. */
export function pageOf(link?: string): number | undefined {
  if (!link) return undefined;
  const value = new URL(link, "http://localhost").searchParams.get("page[number]");
  return value ? Number(value) : undefined;
}

/** Last page number from the collection links. */
export function lastPage(collection: Collection<unknown>, fallback = 1): number {
  return pageOf(collection.links?.last) ?? fallback;
}

/** Exact number of rows behind the page, when the API reported it. */
export function totalOf(collection: Collection<unknown>): number | undefined {
  return collection.meta?.total;
}

/**
 * Walks every page with the largest size. Used where the whole set is needed,
 * such as the assignment checklists, which must not drop rows outside page one.
 */
export async function allPages<T>(
  fetchPage: (query: ListQuery) => Promise<Collection<T>>,
): Promise<Collection<T>> {
  const first = await fetchPage({ page: 1, size: 100 });
  const data = [...first.data];
  const seen = new Set<number>([1]);
  let next = pageOf(first.links?.next);
  while (next !== undefined && !seen.has(next)) {
    seen.add(next);
    const response = await fetchPage({ page: next, size: 100 });
    data.push(...response.data);
    next = pageOf(response.links?.next);
  }
  return { data, meta: first.meta };
}
