export type Resource<TAttributes> = {
  type: string;
  id: string;
  attributes: TAttributes;
  relationships?: Record<string, Relationship>;
};

type Relationship =
  | { data: { type: string; id: string } | null }
  | { data: Array<{ type: string; id: string }> };

export type Document<TAttributes> = {
  data: Resource<TAttributes>;
  links?: Record<string, unknown>;
  meta?: Record<string, unknown>;
};

export type Collection<TAttributes> = {
  data: Array<Resource<TAttributes>>;
  links?: Record<string, unknown>;
  meta?: Record<string, unknown>;
};

export type JsonApiError = {
  status: string;
  title: string;
  detail?: string;
  code?: string;
  source?: { pointer?: string; parameter?: string };
};

export type ErrorDocument = { errors: JsonApiError[] };

export type WriteDocument<TType extends string, TAttributes> = {
  data: {
    type: TType;
    id?: string;
    attributes: TAttributes;
    relationships?: Record<string, { data: { type: string; id: string } }>;
  };
};

export function toIds(values: Array<{ id: string }>): string[] {
  return values.map((value) => value.id);
}
