import { apiRequest } from "@/lib/api/client";
import { allPages, listPath, type ListQuery } from "@/lib/api/list";
import { writeDocument, type Collection, type Document } from "@/lib/api/jsonapi";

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

export const disciplines = {
  list: (query?: ListQuery) =>
    apiRequest<Collection<DisciplineAttributes>>(listPath("/api/admin/disciplines", query)),
  all: () =>
    allPages((query) =>
      apiRequest<Collection<DisciplineAttributes>>(listPath("/api/admin/disciplines", query)),
    ),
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
  modalities: (id: string, query?: ListQuery) =>
    apiRequest<Collection<ModalityAttributes>>(
      listPath(`/api/admin/disciplines/${id}/modalities`, query),
    ),
  allModalities: (id: string) =>
    allPages((query) =>
      apiRequest<Collection<ModalityAttributes>>(
        listPath(`/api/admin/disciplines/${id}/modalities`, query),
      ),
    ),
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
