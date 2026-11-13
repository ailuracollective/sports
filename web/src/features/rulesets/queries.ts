import type { ListQuery } from "@/lib/api/list";

export const rulesetKeys = {
  all: ["rulesets"] as const,
  list: (query: ListQuery = {}) => ["rulesets", "list", query] as const,
  allRulesets: ["rulesets", "all"] as const,
  detail: (rulesetId: string) => ["rulesets", rulesetId] as const,
  versions: (rulesetId: string) => ["rulesets", rulesetId, "versions"] as const,
  versionList: (rulesetId: string, query: ListQuery = {}) =>
    ["rulesets", rulesetId, "versions", "list", query] as const,
  version: (versionId: string) => ["ruleset-versions", versionId] as const,
  transitions: (versionId: string) => ["ruleset-versions", versionId, "transitions"] as const,
  transitionList: (versionId: string, query: ListQuery = {}) =>
    ["ruleset-versions", versionId, "transitions", "list", query] as const,
};
