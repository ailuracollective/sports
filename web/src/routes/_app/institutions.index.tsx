import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";
import { InstitutionsPage } from "@/features/organization/pages/institutions";

export const Route = createFileRoute("/_app/institutions/")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Instituciones · Sports" }] }),
  component: InstitutionsPage,
});
