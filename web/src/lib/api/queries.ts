import { useQuery } from "@tanstack/react-query";
import { useSyncExternalStore } from "react";

import { getSession, subscribeSession } from "./session";
import { auth, health } from "./resources";

export function useSession() {
  return useSyncExternalStore(subscribeSession, getSession, () => null);
}

export const queryKeys = {
  health: ["health"] as const,
  me: ["me"] as const,
  users: ["users"] as const,
  user: (id: string) => ["users", id] as const,
  userRoles: (id: string) => ["users", id, "roles"] as const,
  userPermissions: (id: string) => ["users", id, "permissions"] as const,
  permissions: ["permissions"] as const,
  roles: ["roles"] as const,
  role: (id: string) => ["roles", id] as const,
  rolePermissions: (id: string) => ["roles", id, "permissions"] as const,
  disciplines: ["disciplines"] as const,
  discipline: (id: string) => ["disciplines", id] as const,
  modalities: (disciplineId: string) => ["disciplines", disciplineId, "modalities"] as const,
  modality: (id: string) => ["modalities", id] as const,
  capabilities: ["capabilities"] as const,
  rulesets: ["rulesets"] as const,
  ruleset: (id: string) => ["rulesets", id] as const,
  rulesetVersions: (id: string) => ["rulesets", id, "versions"] as const,
  rulesetVersion: (id: string) => ["ruleset-versions", id] as const,
  rulesetTransitions: (id: string) => ["ruleset-versions", id, "transitions"] as const,
};

export function useHealth() {
  return useQuery({ queryKey: queryKeys.health, queryFn: health.get });
}

export function useMe() {
  const session = useSession();
  return useQuery({
    queryKey: queryKeys.me,
    queryFn: auth.me,
    enabled: session !== null,
    retry: false,
  });
}
