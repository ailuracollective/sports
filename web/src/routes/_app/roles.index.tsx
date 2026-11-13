import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";

import { RolesPage } from "@/features/access/pages/roles";

export const Route = createFileRoute("/_app/roles/")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Roles · Sports" }] }),
  component: RolesPage,
});
