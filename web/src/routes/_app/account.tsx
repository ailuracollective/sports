import { createFileRoute } from "@tanstack/react-router";

import { AccountPage } from "@/features/auth/pages/account";

export const Route = createFileRoute("/_app/account")({
  head: () => ({ meta: [{ title: "Cuenta · Sports" }] }),
  component: AccountPage,
});
