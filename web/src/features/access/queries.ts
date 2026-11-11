import type { ListQuery } from "@/lib/api/list";

export const userKeys = {
  all: ["users"] as const,
  list: (query: ListQuery = {}) => ["users", "list", query] as const,
  detail: (userId: string) => ["users", userId] as const,
  roles: (userId: string) => ["users", userId, "roles"] as const,
  permissions: (userId: string) => ["users", userId, "permissions"] as const,
};

export const permissionKeys = {
  all: ["permissions"] as const,
  list: (query: ListQuery = {}) => ["permissions", "list", query] as const,
  catalog: ["permissions", "catalog"] as const,
};

export const roleKeys = {
  all: ["roles"] as const,
  list: (query: ListQuery = {}) => ["roles", "list", query] as const,
  detail: (roleId: string) => ["roles", roleId] as const,
  permissions: (roleId: string) => ["roles", roleId, "permissions"] as const,
  catalog: ["roles", "catalog"] as const,
};
