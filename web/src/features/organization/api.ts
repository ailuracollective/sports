import { apiRequest } from "@/lib/api/client";
import { allPages, listPath, type ListQuery } from "@/lib/api/list";
import { writeDocument, type Collection, type Document } from "@/lib/api/jsonapi";
import type { MediaUploadAttributes } from "@/lib/api/media";

export type NeighborhoodAttributes = {
  name: string;
  description: string;
  created_at: string;
  updated_at: string;
};

export type InstitutionAttributes = NeighborhoodAttributes & { active: boolean };
export type TeamAttributes = InstitutionAttributes & {
  institution_name?: string;
  athletes_count?: number;
  crest_updated_at?: string;
  crest_url?: string;
};

type NamedInput = { name: string; description?: string };

type InstitutionInput = NamedInput & { neighborhood_id: string };

export const neighborhoods = {
  list: (query?: ListQuery) =>
    apiRequest<Collection<NeighborhoodAttributes>>(listPath("/api/admin/neighborhoods", query)),
  all: () =>
    allPages((query) =>
      apiRequest<Collection<NeighborhoodAttributes>>(listPath("/api/admin/neighborhoods", query)),
    ),
  get: (id: string) =>
    apiRequest<Document<NeighborhoodAttributes>>(`/api/admin/neighborhoods/${id}`),
  create: (input: NamedInput) =>
    apiRequest<Document<NeighborhoodAttributes>>("/api/admin/neighborhoods", {
      method: "POST",
      body: writeDocument("neighborhoods", input),
    }),
  update: (id: string, input: NamedInput) =>
    apiRequest<Document<NeighborhoodAttributes>>(`/api/admin/neighborhoods/${id}`, {
      method: "PATCH",
      body: writeDocument("neighborhoods", input, id),
    }),
};

export const institutions = {
  list: (query?: ListQuery) =>
    apiRequest<Collection<InstitutionAttributes>>(listPath("/api/admin/institutions", query)),
  all: () =>
    allPages((query) =>
      apiRequest<Collection<InstitutionAttributes>>(listPath("/api/admin/institutions", query)),
    ),
  get: (id: string) => apiRequest<Document<InstitutionAttributes>>(`/api/admin/institutions/${id}`),
  create: (input: InstitutionInput) =>
    apiRequest<Document<InstitutionAttributes>>("/api/admin/institutions", {
      method: "POST",
      body: writeDocument("institutions", input),
    }),
  update: (id: string, input: InstitutionInput) =>
    apiRequest<Document<InstitutionAttributes>>(`/api/admin/institutions/${id}`, {
      method: "PATCH",
      body: writeDocument("institutions", input, id),
    }),
  deactivate: (id: string) =>
    apiRequest<void>(`/api/admin/institutions/${id}/deactivate`, { method: "POST" }),
  reactivate: (id: string) =>
    apiRequest<void>(`/api/admin/institutions/${id}/reactivate`, { method: "POST" }),
};

export const teams = {
  list: (institutionId: string, query?: ListQuery) =>
    apiRequest<Collection<TeamAttributes>>(
      listPath(`/api/admin/institutions/${institutionId}/teams`, query),
    ),
  listAll: (query?: ListQuery) =>
    apiRequest<Collection<TeamAttributes>>(listPath("/api/admin/teams", query)),
  allGlobal: () =>
    allPages((query) =>
      apiRequest<Collection<TeamAttributes>>(listPath("/api/admin/teams", query)),
    ),
  all: (institutionId: string) =>
    allPages((query) =>
      apiRequest<Collection<TeamAttributes>>(
        listPath(`/api/admin/institutions/${institutionId}/teams`, query),
      ),
    ),
  get: (id: string) => apiRequest<Document<TeamAttributes>>(`/api/admin/teams/${id}`),
  create: (institutionId: string, input: NamedInput) =>
    apiRequest<Document<TeamAttributes>>(`/api/admin/institutions/${institutionId}/teams`, {
      method: "POST",
      body: writeDocument("teams", input),
    }),
  update: (id: string, input: NamedInput) =>
    apiRequest<Document<TeamAttributes>>(`/api/admin/teams/${id}`, {
      method: "PATCH",
      body: writeDocument("teams", input, id),
    }),
  requestCrestUpload: (id: string, contentType: string, size: number) =>
    apiRequest<Document<MediaUploadAttributes>>(`/api/admin/teams/${id}/crest/upload-url`, {
      method: "POST",
      body: writeDocument("media-uploads", { content_type: contentType, size }),
    }),
  confirmCrest: (id: string) =>
    apiRequest<void>(`/api/admin/teams/${id}/crest/confirm`, { method: "POST" }),
  deactivate: (id: string) =>
    apiRequest<void>(`/api/admin/teams/${id}/deactivate`, { method: "POST" }),
};
