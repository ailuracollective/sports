import { apiRequest } from "@/lib/api/client";
import { allPages, listPath, type ListQuery } from "@/lib/api/list";
import { writeDocument, type Collection, type Document } from "@/lib/api/jsonapi";

export type SeasonAttributes = {
  name: string;
  age_reference_date: string;
  start_date: string;
  end_date: string;
  created_at: string;
  updated_at: string;
};

export type ChampionshipAttributes = {
  name: string;
  season_id?: string;
  created_at: string;
  updated_at: string;
};

export type CompetitionAttributes = {
  name: string;
  modality_id: string;
  ruleset_version_id: string;
  policy: string;
  created_at: string;
  updated_at: string;
};

type SeasonInput = {
  name: string;
  age_reference_date: string;
  start_date?: string;
  end_date?: string;
};

export const seasons = {
  list: (query?: ListQuery) =>
    apiRequest<Collection<SeasonAttributes>>(listPath("/api/admin/seasons", query)),
  all: () =>
    allPages((query) =>
      apiRequest<Collection<SeasonAttributes>>(listPath("/api/admin/seasons", query)),
    ),
  get: (id: string) => apiRequest<Document<SeasonAttributes>>(`/api/admin/seasons/${id}`),
  create: (input: SeasonInput) =>
    apiRequest<Document<SeasonAttributes>>("/api/admin/seasons", {
      method: "POST",
      body: writeDocument("seasons", input),
    }),
  update: (id: string, input: Partial<SeasonInput>) =>
    apiRequest<Document<SeasonAttributes>>(`/api/admin/seasons/${id}`, {
      method: "PATCH",
      body: writeDocument("seasons", input, id),
    }),
};

export const championships = {
  list: (seasonId: string, query?: ListQuery) =>
    apiRequest<Collection<ChampionshipAttributes>>(
      listPath(`/api/admin/seasons/${seasonId}/championships`, query),
    ),
  get: (id: string) =>
    apiRequest<Document<ChampionshipAttributes>>(`/api/admin/championships/${id}`),
  create: (seasonId: string, input: { name: string }) =>
    apiRequest<Document<ChampionshipAttributes>>(`/api/admin/seasons/${seasonId}/championships`, {
      method: "POST",
      body: writeDocument("championships", input),
    }),
  update: (id: string, input: { name?: string }) =>
    apiRequest<Document<ChampionshipAttributes>>(`/api/admin/championships/${id}`, {
      method: "PATCH",
      body: writeDocument("championships", input, id),
    }),
};

export const competitions = {
  list: (championshipId: string, query?: ListQuery) =>
    apiRequest<Collection<CompetitionAttributes>>(
      listPath(`/api/admin/championships/${championshipId}/competitions`, query),
    ),
  get: (id: string) => apiRequest<Document<CompetitionAttributes>>(`/api/admin/competitions/${id}`),
  create: (
    championshipId: string,
    input: { name: string; modality_id: string; ruleset_version_id: string; policy?: string },
  ) =>
    apiRequest<Document<CompetitionAttributes>>(
      `/api/admin/championships/${championshipId}/competitions`,
      {
        method: "POST",
        body: writeDocument("competitions", input),
      },
    ),
  update: (id: string, input: { name?: string; policy?: string }) =>
    apiRequest<Document<CompetitionAttributes>>(`/api/admin/competitions/${id}`, {
      method: "PATCH",
      body: writeDocument("competitions", input, id),
    }),
};
