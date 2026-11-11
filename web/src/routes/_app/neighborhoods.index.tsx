import { createFileRoute } from "@tanstack/react-router";

import { NeighborhoodsPage } from "@/features/organization/pages/neighborhoods";

export const Route = createFileRoute("/_app/neighborhoods/")({
  head: () => ({ meta: [{ title: "Barrios · Sports" }] }),
  component: NeighborhoodsPage,
});
