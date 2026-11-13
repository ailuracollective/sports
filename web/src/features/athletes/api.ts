import { apiRequest } from "@/lib/api/client";
import { listPath, type ListQuery } from "@/lib/api/list";
import { writeDocument, type Collection, type Document } from "@/lib/api/jsonapi";
import type { MediaAttributes, MediaUploadAttributes } from "@/lib/api/media";

export type AthleteAttributes = {
  first_name: string;
  last_name: string;
  name: string;
  document_number: string;
  foreigner: boolean;
  birth_date: string;
  media?: MediaAttributes[];
  created_at: string;
  updated_at: string;
};

export type AthleteSummaryAttributes = AthleteAttributes & {
  institution_id?: string;
  institution_name?: string;
  team_id?: string;
  team_name?: string;
};

export type AffiliationAttributes = {
  start_date: string;
  end_date: string | null;
  created_at: string;
  updated_at: string;
};

export type AthleteInput = {
  first_name: string;
  last_name: string;
  document_number: string;
  foreigner: boolean;
  birth_date: string;
  institution_id?: string;
  start_date?: string;
};
type AffiliationInput = { institution_id: string; start_date: string };

export type BatchAthleteInput = AthleteInput;
export type BatchAthleteRequest = {
  team_id: string;
  start_date: string;
  athletes: BatchAthleteInput[];
};

export const athletes = {
  list: (query?: ListQuery) =>
    apiRequest<Collection<AthleteSummaryAttributes>>(listPath("/api/admin/athletes", query)),
  get: (id: string) => apiRequest<Document<AthleteAttributes>>(`/api/admin/athletes/${id}`),
  create: (input: AthleteInput) =>
    apiRequest<Document<AthleteAttributes>>("/api/admin/athletes", {
      method: "POST",
      body: writeDocument("athletes", input),
    }),
  batch: (input: BatchAthleteRequest) =>
    apiRequest<Collection<AthleteAttributes>>("/api/admin/athletes/batch", {
      method: "POST",
      body: writeDocument("athlete-batches", input),
    }),
  requestPhotoUpload: (id: string, contentType: string, size: number) =>
    apiRequest<Document<MediaUploadAttributes>>(`/api/admin/athletes/${id}/photo/upload-url`, {
      method: "POST",
      body: writeDocument("media-uploads", { content_type: contentType, size }),
    }),
  confirmPhoto: (id: string) =>
    apiRequest<void>(`/api/admin/athletes/${id}/photo/confirm`, { method: "POST" }),
  update: (id: string, input: AthleteInput) =>
    apiRequest<Document<AthleteAttributes>>(`/api/admin/athletes/${id}`, {
      method: "PATCH",
      body: writeDocument("athletes", input, id),
    }),
  affiliations: (athleteId: string, query?: ListQuery) =>
    apiRequest<Collection<AffiliationAttributes>>(
      listPath(`/api/admin/athletes/${athleteId}/affiliations`, query),
    ),
  teamRoster: (teamId: string, query?: ListQuery) =>
    apiRequest<Collection<AthleteAttributes>>(
      listPath(`/api/admin/teams/${teamId}/athletes`, query),
    ),
  assign: (athleteId: string, input: AffiliationInput) =>
    apiRequest<Document<AffiliationAttributes>>(`/api/admin/athletes/${athleteId}/affiliations`, {
      method: "POST",
      body: writeDocument("affiliations", input),
    }),
  end: (athleteId: string, affiliationId: string, end_date: string) =>
    apiRequest<Document<AffiliationAttributes>>(
      `/api/admin/athletes/${athleteId}/affiliations/${affiliationId}/end`,
      {
        method: "POST",
        body: writeDocument("affiliations", { end_date }),
      },
    ),
};
