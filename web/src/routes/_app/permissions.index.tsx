import { createFileRoute } from "@tanstack/react-router";

import { PermissionsPage } from "@/features/access/pages/permissions";

export const Route = createFileRoute("/_app/permissions/")({
  head: () => ({ meta: [{ title: "Permisos · Sports" }] }),
  component: PermissionsPage,
});
