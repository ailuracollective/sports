import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";

import { NeighborhoodsPage } from "@/features/organization/pages/neighborhoods";

export const Route = createFileRoute("/_app/neighborhoods/")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Barrios · Sports" }] }),
  component: NeighborhoodsPage,
});
