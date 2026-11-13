export type Resource<TAttributes> = {
  type: string;
  id: string;
  attributes: TAttributes;
  relationships?: Record<string, Relationship>;
};

type Relationship =
  | { data: { type: string; id: string } | null }
  | { data: Array<{ type: string; id: string }> };

export type PageLinks = {
  self?: string;
  first?: string;
  last?: string;
  next?: string;
  prev?: string;
};

export type Document<TAttributes> = {
  data: Resource<TAttributes>;
  links?: Record<string, unknown>;
  meta?: Record<string, unknown>;
};

export type Collection<TAttributes> = {
  data: Array<Resource<TAttributes>>;
  links?: PageLinks;
  meta?: { total?: number } & Record<string, unknown>;
};

export type JsonApiError = {
  status: string;
  title: string;
  detail?: string;
  code?: string;
  source?: { pointer?: string; parameter?: string };
};

export type ErrorDocument = { errors: JsonApiError[] };

/** Id of a singular JSON:API relationship, or undefined when it is absent or null. */
export function relationshipId(
  relationships: Resource<unknown>["relationships"],
  name: string,
): string | undefined {
  const data = relationships?.[name]?.data;
  if (!data || Array.isArray(data) || typeof data !== "object" || !("id" in data)) return undefined;
  return typeof data.id === "string" ? data.id : undefined;
}

export type WriteDocument<TType extends string, TAttributes> = {
  data: {
    type: TType;
    id?: string;
    attributes: TAttributes;
    relationships?: Record<string, { data: { type: string; id: string } }>;
  };
};

/** Builds the JSON:API body for a create or update request. */
export function writeDocument<TType extends string, TAttributes>(
  type: TType,
  attributes: TAttributes,
  id?: string,
) {
  return { data: { type, ...(id === undefined ? {} : { id }), attributes } };
}

/** Builds a JSON:API to-many relationship document. */
export function toMany(type: string, ids: string[]) {
  return { data: ids.map((id) => ({ type, id })) };
}

export function toIds(values: Array<{ id: string }>): string[] {
  return values.map((value) => value.id);
}
