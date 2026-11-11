import { apiRequest } from "@/lib/api/client";
import { allPages, listPath, type ListQuery } from "@/lib/api/list";
import type { Collection } from "@/lib/api/jsonapi";

export type CapabilityParameterType = "string" | "integer" | "number" | "boolean";

export type CapabilityParameter = {
  name: string;
  type: CapabilityParameterType;
  required: boolean;
};

export type CapabilityAttributes = {
  version: number;
  name: string;
  description: string;
  parameters: CapabilityParameter[];
};

export const capabilities = {
  list: (query?: ListQuery) =>
    apiRequest<Collection<CapabilityAttributes>>(listPath("/api/admin/capabilities", query)),
  all: () =>
    allPages((query) =>
      apiRequest<Collection<CapabilityAttributes>>(listPath("/api/admin/capabilities", query)),
    ),
};
