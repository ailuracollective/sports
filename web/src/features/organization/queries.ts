import type { ListQuery } from "@/lib/api/list";

export const organizationKeys = {
  neighborhoods: ["neighborhoods"] as const,
  neighborhoodList: (query: ListQuery = {}) => ["neighborhoods", "list", query] as const,
  allNeighborhoods: ["neighborhoods", "all"] as const,
  neighborhood: (neighborhoodId: string) => ["neighborhoods", neighborhoodId] as const,

  institutions: ["institutions"] as const,
  institutionList: (query: ListQuery = {}) => ["institutions", "list", query] as const,
  allInstitutions: ["institutions", "all"] as const,
  institution: (institutionId: string) => ["institutions", institutionId] as const,

  teamList: (institutionId: string, query: ListQuery = {}) =>
    ["institutions", institutionId, "teams", "list", query] as const,
  teams: (institutionId: string) => ["institutions", institutionId, "teams"] as const,
  allTeams: (institutionId: string) => ["institutions", institutionId, "teams", "all"] as const,
  allTeamsList: (query: ListQuery = {}) => ["teams", "list", query] as const,
  allTeamsGlobal: ["teams", "all"] as const,
  allTeamsRoot: ["teams"] as const,
  team: (teamId: string) => ["teams", teamId] as const,
};
