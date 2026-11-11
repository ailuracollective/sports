import type { ListQuery } from "@/lib/api/list";

export const disciplineKeys = {
  all: ["disciplines"] as const,
  list: (query: ListQuery = {}) => ["disciplines", "list", query] as const,
  catalog: ["disciplines", "catalog"] as const,
  detail: (disciplineId: string) => ["disciplines", disciplineId] as const,
  modalities: (disciplineId: string) => ["disciplines", disciplineId, "modalities"] as const,
  modalityList: (disciplineId: string, query: ListQuery = {}) =>
    ["disciplines", disciplineId, "modalities", "list", query] as const,
  allModalities: (disciplineId: string) =>
    ["disciplines", disciplineId, "modalities", "all"] as const,
  modality: (modalityId: string) => ["modalities", modalityId] as const,
};
