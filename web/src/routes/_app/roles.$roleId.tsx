import { createFileRoute } from "@tanstack/react-router";

import { RoleDetailPage } from "@/features/access/pages/role";

export const Route = createFileRoute("/_app/roles/$roleId")({
  head: () => ({ meta: [{ title: "Rol · Sports" }] }),
  component: RoleDetailPage,
});
