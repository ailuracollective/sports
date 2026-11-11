import { createFileRoute } from "@tanstack/react-router";

import { RolesPage } from "@/features/access/pages/roles";

export const Route = createFileRoute("/_app/roles/")({
  head: () => ({ meta: [{ title: "Roles · Sports" }] }),
  component: RolesPage,
});
