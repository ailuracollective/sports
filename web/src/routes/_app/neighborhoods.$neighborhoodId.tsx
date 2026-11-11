import { createFileRoute } from "@tanstack/react-router";

import { NeighborhoodDetailPage } from "@/features/organization/pages/neighborhood";

export const Route = createFileRoute("/_app/neighborhoods/$neighborhoodId")({
  head: () => ({ meta: [{ title: "Barrio · Sports" }] }),
  component: NeighborhoodDetailPage,
});
