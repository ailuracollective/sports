import { createFileRoute } from "@tanstack/react-router";

import { UsersPage } from "@/features/access/pages/users";

export const Route = createFileRoute("/_app/users/")({
  head: () => ({ meta: [{ title: "Cuentas · Sports" }] }),
  component: UsersPage,
});
