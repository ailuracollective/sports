import { createFileRoute } from "@tanstack/react-router";

import { ApiPage } from "@/features/settings/pages/api-status";

export const Route = createFileRoute("/_app/settings/api")({
  head: () => ({ meta: [{ title: "API · Sports" }] }),
  component: ApiPage,
});
