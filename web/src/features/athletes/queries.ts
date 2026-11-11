import type { ListQuery } from "@/lib/api/list";

export const athleteKeys = {
  athletes: ["athletes"] as const,
  athleteList: (query: ListQuery = {}) => ["athletes", "list", query] as const,
  athlete: (athleteId: string) => ["athletes", athleteId] as const,
  affiliationList: (athleteId: string, query: ListQuery = {}) =>
    ["athletes", athleteId, "affiliations", "list", query] as const,
  affiliations: (athleteId: string) => ["athletes", athleteId, "affiliations"] as const,
  teamRosterList: (teamId: string, query: ListQuery = {}) =>
    ["teams", teamId, "athletes", "list", query] as const,
  teamRoster: (teamId: string) => ["teams", teamId, "athletes"] as const,
};
