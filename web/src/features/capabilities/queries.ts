import type { ListQuery } from "@/lib/api/list";

export const capabilityKeys = {
  all: ["capabilities"] as const,
  list: (query: ListQuery = {}) => ["capabilities", "list", query] as const,
  catalog: ["capabilities", "catalog"] as const,
};
