import { createFileRoute } from "@tanstack/react-router";

import { UserDetailPage } from "@/features/access/pages/user";

export const Route = createFileRoute("/_app/users/$userId")({
  head: () => ({ meta: [{ title: "Cuenta · Sports" }] }),
  component: UserDetailPage,
});
