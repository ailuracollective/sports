import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";
import { TeamDetailPage } from "@/features/organization/pages/team";

export const Route = createFileRoute("/_app/teams/$teamId")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Equipo · Sports" }] }),
  component: TeamDetailPage,
});
