import { apiRequest, toSession, type TokenAttributes } from "./client";
import type { Collection, Document } from "./jsonapi";
import { setSession, type Session } from "./session";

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

export type DisciplineAttributes = {
  code: string;
  name: string;
  description: string;
  source: "builtin" | "custom";
  active: boolean;
  created_at: string;
  updated_at: string;
};

export type ModalityAttributes = DisciplineAttributes;

export type CapabilityParameterType = "string" | "integer" | "number" | "boolean";

export type CapabilityParameter = {
  name: string;
  type: CapabilityParameterType;
  required: boolean;
};

export type CapabilityAttributes = {
  version: number;
  name: string;
  description: string;
  parameters: CapabilityParameter[];
};

export type RulesetState = "draft" | "validated" | "published" | "superseded";

export type CapabilityValue = {
  code: string;
  version: number;
  parameters: Record<string, unknown>;
};

export type RulesetAttributes = {
  code: string;
  name: string;
  description: string;
  created_at: string;
  updated_at: string;
};

export type RulesetVersionAttributes = {
  revision: number;
  state: RulesetState;
  version: number;
  created_by?: string;
  published_by?: string;
  published_at?: string;
  capabilities: CapabilityValue[];
  created_at: string;
  updated_at: string;
};

export type RulesetTransitionAttributes = {
  from_state: RulesetState;
  to_state: RulesetState;
  event: "validate" | "publish" | "supersede" | "return_to_draft";
  actor: string;
  created_at: string;
};

type NamedInput = { name: string; description?: string };

function writeDocument<TType extends string, TAttributes>(
  type: TType,
  attributes: TAttributes,
  id?: string,
) {
  return { data: { type, ...(id === undefined ? {} : { id }), attributes } };
}

function toMany(type: string, ids: string[]) {
  return { data: ids.map((id) => ({ type, id })) };
}

export const auth = {
  async login(email: string, password: string): Promise<Session> {
    const document = await apiRequest<Document<TokenAttributes>>("/api/auth/login", {
      method: "POST",
      auth: false,
      body: writeDocument("sessions", { email, password }),
    });
    const session = toSession(document.data.attributes);
    setSession(session);
    return session;
  },

  async register(email: string, name: string, password: string): Promise<void> {
    await apiRequest<Document<UserAttributes>>("/api/auth/register", {
      method: "POST",
      auth: false,
      body: writeDocument("users", { email, name, password }),
    });
  },

  me: () => apiRequest<Document<UserAttributes>>("/api/auth/me"),

  async logout(): Promise<void> {
    await apiRequest<void>("/api/auth/logout", { method: "POST" });
    setSession(null);
  },

  forgotPassword: (email: string) =>
    apiRequest<void>("/api/auth/password/forgot", {
      method: "POST",
      auth: false,
      body: writeDocument("password-resets", { email }),
    }),

  resetPassword: (token: string, password: string) =>
    apiRequest<void>("/api/auth/password/reset", {
      method: "POST",
      auth: false,
      body: writeDocument("password-resets", { token, password }),
    }),

  changePassword: (currentPassword: string, newPassword: string) =>
    apiRequest<void>("/api/auth/password/change", {
      method: "POST",
      body: writeDocument("password-changes", {
        current_password: currentPassword,
        new_password: newPassword,
      }),
    }),
};

export const users = {
  list: () => apiRequest<Collection<UserAttributes>>("/api/admin/users"),
  get: (id: string) => apiRequest<Document<UserAttributes>>(`/api/admin/users/${id}`),
  roles: (id: string) => apiRequest<Collection<RoleAttributes>>(`/api/admin/users/${id}/roles`),
  setRoles: (id: string, roleIds: string[]) =>
    apiRequest<Collection<RoleAttributes>>(`/api/admin/users/${id}/roles`, {
      method: "PUT",
      body: toMany("roles", roleIds),
    }),
  permissions: (id: string) =>
    apiRequest<Collection<PermissionAttributes>>(`/api/admin/users/${id}/permissions`),
  setPermissions: (id: string, permissionIds: string[]) =>
    apiRequest<Collection<PermissionAttributes>>(`/api/admin/users/${id}/permissions`, {
      method: "PUT",
      body: toMany("permissions", permissionIds),
    }),
};

export const permissions = {
  list: () => apiRequest<Collection<PermissionAttributes>>("/api/admin/permissions"),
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
  list: () => apiRequest<Collection<RoleAttributes>>("/api/admin/roles"),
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
  permissions: (id: string) =>
    apiRequest<Collection<PermissionAttributes>>(`/api/admin/roles/${id}/permissions`),
  setPermissions: (id: string, permissionIds: string[]) =>
    apiRequest<Collection<PermissionAttributes>>(`/api/admin/roles/${id}/permissions`, {
      method: "PUT",
      body: toMany("permissions", permissionIds),
    }),
};

export const disciplines = {
  list: () => apiRequest<Collection<DisciplineAttributes>>("/api/admin/disciplines"),
  get: (id: string) => apiRequest<Document<DisciplineAttributes>>(`/api/admin/disciplines/${id}`),
  create: (input: { code: string; name: string; description?: string }) =>
    apiRequest<Document<DisciplineAttributes>>("/api/admin/disciplines", {
      method: "POST",
      body: writeDocument("disciplines", input),
    }),
  update: (id: string, input: { name?: string; description?: string }) =>
    apiRequest<Document<DisciplineAttributes>>(`/api/admin/disciplines/${id}`, {
      method: "PATCH",
      body: writeDocument("disciplines", input, id),
    }),
  deactivate: (id: string) =>
    apiRequest<void>(`/api/admin/disciplines/${id}/deactivate`, { method: "POST" }),
  modalities: (id: string) =>
    apiRequest<Collection<ModalityAttributes>>(`/api/admin/disciplines/${id}/modalities`),
  createModality: (id: string, input: { code: string; name: string; description?: string }) =>
    apiRequest<Document<ModalityAttributes>>(`/api/admin/disciplines/${id}/modalities`, {
      method: "POST",
      body: writeDocument("modalities", input),
    }),
};

export const modalities = {
  get: (id: string) => apiRequest<Document<ModalityAttributes>>(`/api/admin/modalities/${id}`),
  update: (id: string, input: { name?: string; description?: string }) =>
    apiRequest<Document<ModalityAttributes>>(`/api/admin/modalities/${id}`, {
      method: "PATCH",
      body: writeDocument("modalities", input, id),
    }),
  deactivate: (id: string) =>
    apiRequest<void>(`/api/admin/modalities/${id}/deactivate`, { method: "POST" }),
};

export const capabilities = {
  list: () => apiRequest<Collection<CapabilityAttributes>>("/api/admin/capabilities"),
};

export const rulesets = {
  list: () => apiRequest<Collection<RulesetAttributes>>("/api/admin/rulesets"),
  create: (input: { code: string; name: string; description?: string; modalityId: string }) => {
    const { modalityId, ...attributes } = input;
    return apiRequest<Document<RulesetAttributes>>("/api/admin/rulesets", {
      method: "POST",
      body: {
        data: {
          type: "rulesets",
          attributes,
          relationships: { modality: { data: { type: "modalities", id: modalityId } } },
        },
      },
    });
  },
  get: (id: string) => apiRequest<Document<RulesetAttributes>>(`/api/admin/rulesets/${id}`),
  versions: (id: string) =>
    apiRequest<Collection<RulesetVersionAttributes>>(`/api/admin/rulesets/${id}/versions`),
  createVersion: (id: string, values: CapabilityValue[]) =>
    apiRequest<Document<RulesetVersionAttributes>>(`/api/admin/rulesets/${id}/versions`, {
      method: "POST",
      body: writeDocument("ruleset-versions", { capabilities: values }),
    }),
};

export const rulesetVersions = {
  get: (id: string) =>
    apiRequest<Document<RulesetVersionAttributes>>(`/api/admin/ruleset-versions/${id}`),
  update: (id: string, version: number, values: CapabilityValue[]) =>
    apiRequest<Document<RulesetVersionAttributes>>(`/api/admin/ruleset-versions/${id}`, {
      method: "PATCH",
      body: writeDocument("ruleset-versions", { version, capabilities: values }, id),
    }),
  transitions: (id: string) =>
    apiRequest<Collection<RulesetTransitionAttributes>>(
      `/api/admin/ruleset-versions/${id}/transitions`,
    ),
  validate: (id: string) =>
    apiRequest<Document<RulesetVersionAttributes>>(`/api/admin/ruleset-versions/${id}/validate`, {
      method: "POST",
    }),
  publish: (id: string) =>
    apiRequest<Document<RulesetVersionAttributes>>(`/api/admin/ruleset-versions/${id}/publish`, {
      method: "POST",
    }),
  returnToDraft: (id: string) =>
    apiRequest<Document<RulesetVersionAttributes>>(
      `/api/admin/ruleset-versions/${id}/return-to-draft`,
      { method: "POST" },
    ),
  supersede: (id: string) =>
    apiRequest<Document<RulesetVersionAttributes>>(`/api/admin/ruleset-versions/${id}/supersede`, {
      method: "POST",
    }),
};

export type HealthService = {
  name: string;
  status: string;
};

export type HealthAttributes = {
  status: string;
  services: HealthService[];
};

export const health = {
  get: () =>
    apiRequest<Document<HealthAttributes>>("/api/health", {
      auth: false,
      acceptStatus: [503],
    }),
};
