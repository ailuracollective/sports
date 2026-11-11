import type { Resource } from "@/lib/api/jsonapi";

/** Id of a singular JSON:API relationship, or undefined when it is absent or null. */
export function relationshipId(
  relationships: Resource<unknown>["relationships"],
  name: string,
): string | undefined {
  const data = relationships?.[name]?.data;
  if (!data || Array.isArray(data) || typeof data !== "object" || !("id" in data)) return undefined;
  return typeof data.id === "string" ? data.id : undefined;
}
