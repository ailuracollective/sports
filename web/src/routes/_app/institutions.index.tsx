import { createFileRoute } from "@tanstack/react-router";

import { InstitutionsPage } from "@/features/organization/pages/institutions";

export const Route = createFileRoute("/_app/institutions/")({
  head: () => ({ meta: [{ title: "Instituciones · Sports" }] }),
  component: InstitutionsPage,
});
