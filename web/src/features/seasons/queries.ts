import { queryOptions } from "@tanstack/react-query";

import { seasons } from "./api";

export const seasonKeys = {
  all: ["seasons"] as const,
  lists: () => [...seasonKeys.all, "list"] as const,
  list: (query: unknown) => [...seasonKeys.lists(), query] as const,
  details: () => [...seasonKeys.all, "detail"] as const,
  detail: (id: string) => [...seasonKeys.details(), id] as const,
};

export function seasonListQuery(query: unknown) {
  return queryOptions({
    queryKey: seasonKeys.list(query),
    queryFn: () => seasons.list(query as never),
  });
}
