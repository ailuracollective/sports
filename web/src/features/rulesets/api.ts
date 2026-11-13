import { apiRequest } from "@/lib/api/client";
import { allPages, listPath, type ListQuery } from "@/lib/api/list";
import { writeDocument, type Collection, type Document } from "@/lib/api/jsonapi";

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

export const rulesets = {
  list: (query?: ListQuery) =>
    apiRequest<Collection<RulesetAttributes>>(listPath("/api/admin/rulesets", query)),
  all: () =>
    allPages((query) =>
      apiRequest<Collection<RulesetAttributes>>(listPath("/api/admin/rulesets", query)),
    ),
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
  versions: (id: string, query?: ListQuery) =>
    apiRequest<Collection<RulesetVersionAttributes>>(
      listPath(`/api/admin/rulesets/${id}/versions`, query),
    ),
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
  transitions: (id: string, query?: ListQuery) =>
    apiRequest<Collection<RulesetTransitionAttributes>>(
      listPath(`/api/admin/ruleset-versions/${id}/transitions`, query),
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
