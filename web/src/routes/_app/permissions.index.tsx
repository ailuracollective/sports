import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";

import { PermissionsPage } from "@/features/access/pages/permissions";

export const Route = createFileRoute("/_app/permissions/")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Permisos · Sports" }] }),
  component: PermissionsPage,
});
