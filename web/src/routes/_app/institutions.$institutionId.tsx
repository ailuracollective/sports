import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";

import { InstitutionDetailPage } from "@/features/organization/pages/institution";

export const Route = createFileRoute("/_app/institutions/$institutionId")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Institución · Sports" }] }),
  component: InstitutionDetailPage,
});
