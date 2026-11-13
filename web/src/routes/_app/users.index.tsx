import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";

import { UsersPage } from "@/features/access/pages/users";

export const Route = createFileRoute("/_app/users/")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Cuentas · Sports" }] }),
  component: UsersPage,
});
