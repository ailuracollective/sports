import { createFileRoute } from "@tanstack/react-router";

import { OverviewPage } from "@/features/overview/pages/overview";

export const Route = createFileRoute("/_app/")({
  head: () => ({ meta: [{ title: "Temporada · Sports" }] }),
  component: OverviewPage,
});
