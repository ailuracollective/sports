import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";
import { TeamsPage } from "@/features/organization/pages/teams";

export const Route = createFileRoute("/_app/teams/")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Equipos · Sports" }] }),
  component: TeamsPage,
});
