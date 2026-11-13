import { queryOptions, useQuery } from "@tanstack/react-query";

import { todayISO } from "@/lib/format";
import { seasons } from "./api";

export const seasonKeys = {
  all: ["seasons"] as const,
  lists: () => [...seasonKeys.all, "list"] as const,
  list: (query: unknown) => [...seasonKeys.lists(), query] as const,
  details: () => [...seasonKeys.all, "detail"] as const,
  detail: (id: string) => [...seasonKeys.details(), id] as const,
  championships: ["championships"] as const,
  allChampionships: ["championships", "all"] as const,
  allSeasons: ["seasons", "all"] as const,
  championshipList: (query: unknown) => [...seasonKeys.championships, "list", query] as const,
  championship: (id: string) => [...seasonKeys.championships, id] as const,
  competitions: (championshipId: string) =>
    [...seasonKeys.championships, championshipId, "competitions"] as const,
  competitionList: (championshipId: string, query: unknown) =>
    [...seasonKeys.competitions(championshipId), "list", query] as const,
};

export function seasonListQuery(query: unknown) {
  return queryOptions({
    queryKey: seasonKeys.list(query),
    queryFn: () => seasons.list(query as never),
  });
}

/**
 * The season whose date range contains today, or the latest season when none
 * does. The API has no active flag, so the dates are the source of truth.
 */
export function useActiveSeason() {
  const query = useQuery({ queryKey: seasonKeys.allSeasons, queryFn: seasons.all });
  const all = [...(query.data?.data ?? [])].sort((a, b) =>
    (b.attributes.start_date || b.attributes.created_at).localeCompare(
      a.attributes.start_date || a.attributes.created_at,
    ),
  );
  const today = todayISO();
  const active =
    all.find(
      (season) =>
        season.attributes.start_date &&
        season.attributes.end_date &&
        season.attributes.start_date <= today &&
        season.attributes.end_date >= today,
    ) ?? all[0];
  return { ...query, active, all };
}
