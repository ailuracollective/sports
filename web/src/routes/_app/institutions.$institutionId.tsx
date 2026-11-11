import { createFileRoute } from "@tanstack/react-router";

import { InstitutionDetailPage } from "@/features/organization/pages/institution";

export const Route = createFileRoute("/_app/institutions/$institutionId")({
  head: () => ({ meta: [{ title: "Institución · Sports" }] }),
  component: InstitutionDetailPage,
});
