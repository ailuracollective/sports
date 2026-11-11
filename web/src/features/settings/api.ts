import { apiRequest } from "@/lib/api/client";
import type { Document } from "@/lib/api/jsonapi";

export type HealthService = {
  name: string;
  status: string;
};

export type HealthAttributes = {
  status: string;
  services: HealthService[];
};

export const health = {
  get: () =>
    apiRequest<Document<HealthAttributes>>("/api/health", {
      auth: false,
      acceptStatus: [503],
    }),
};
