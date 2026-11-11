import { apiRequest } from "@/lib/api/client";
import { allPages, listPath, type ListQuery } from "@/lib/api/list";
import { toMany, writeDocument, type Collection, type Document } from "@/lib/api/jsonapi";

export type UserAttributes = {
  email: string;
  name: string;
  created_at: string;
  updated_at: string;
};

export type PermissionAttributes = {
  name: string;
  description: string;
  created_at: string;
  updated_at: string;
};

export type RoleAttributes = PermissionAttributes;

type NamedInput = { name: string; description?: string };

export const users = {
  list: (query?: ListQuery) =>
    apiRequest<Collection<UserAttributes>>(listPath("/api/admin/users", query)),
  get: (id: string) => apiRequest<Document<UserAttributes>>(`/api/admin/users/${id}`),
  allRoles: (id: string) =>
    allPages((query) =>
      apiRequest<Collection<RoleAttributes>>(listPath(`/api/admin/users/${id}/roles`, query)),
    ),
  setRoles: (id: string, roleIds: string[]) =>
    apiRequest<Collection<RoleAttributes>>(`/api/admin/users/${id}/roles`, {
      method: "PUT",
      body: toMany("roles", roleIds),
    }),
  allPermissions: (id: string) =>
    allPages((query) =>
      apiRequest<Collection<PermissionAttributes>>(
        listPath(`/api/admin/users/${id}/permissions`, query),
      ),
    ),
  setPermissions: (id: string, permissionIds: string[]) =>
    apiRequest<Collection<PermissionAttributes>>(`/api/admin/users/${id}/permissions`, {
      method: "PUT",
      body: toMany("permissions", permissionIds),
    }),
};

export const permissions = {
  list: (query?: ListQuery) =>
    apiRequest<Collection<PermissionAttributes>>(listPath("/api/admin/permissions", query)),
  all: () =>
    allPages((query) =>
      apiRequest<Collection<PermissionAttributes>>(listPath("/api/admin/permissions", query)),
    ),
  get: (id: string) => apiRequest<Document<PermissionAttributes>>(`/api/admin/permissions/${id}`),
  create: (input: NamedInput) =>
    apiRequest<Document<PermissionAttributes>>("/api/admin/permissions", {
      method: "POST",
      idempotencyKey: true,
      body: writeDocument("permissions", input),
    }),
  update: (id: string, input: NamedInput) =>
    apiRequest<Document<PermissionAttributes>>(`/api/admin/permissions/${id}`, {
      method: "PATCH",
      body: writeDocument("permissions", input, id),
    }),
  remove: (id: string) =>
    apiRequest<void>(`/api/admin/permissions/${id}`, {
      method: "DELETE",
      idempotencyKey: true,
    }),
};

export const roles = {
  list: (query?: ListQuery) =>
    apiRequest<Collection<RoleAttributes>>(listPath("/api/admin/roles", query)),
  all: () =>
    allPages((query) =>
      apiRequest<Collection<RoleAttributes>>(listPath("/api/admin/roles", query)),
    ),
  get: (id: string) => apiRequest<Document<RoleAttributes>>(`/api/admin/roles/${id}`),
  create: (input: NamedInput) =>
    apiRequest<Document<RoleAttributes>>("/api/admin/roles", {
      method: "POST",
      idempotencyKey: true,
      body: writeDocument("roles", input),
    }),
  update: (id: string, input: NamedInput) =>
    apiRequest<Document<RoleAttributes>>(`/api/admin/roles/${id}`, {
      method: "PATCH",
      body: writeDocument("roles", input, id),
    }),
  remove: (id: string) =>
    apiRequest<void>(`/api/admin/roles/${id}`, { method: "DELETE", idempotencyKey: true }),
  allPermissions: (id: string) =>
    allPages((query) =>
      apiRequest<Collection<PermissionAttributes>>(
        listPath(`/api/admin/roles/${id}/permissions`, query),
      ),
    ),
  setPermissions: (id: string, permissionIds: string[]) =>
    apiRequest<Collection<PermissionAttributes>>(`/api/admin/roles/${id}/permissions`, {
      method: "PUT",
      body: toMany("permissions", permissionIds),
    }),
};
