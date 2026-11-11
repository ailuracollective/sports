import { createFileRoute } from "@tanstack/react-router";

import { TeamDetailPage } from "@/features/organization/pages/team";

export const Route = createFileRoute("/_app/teams/$teamId")({
  head: () => ({ meta: [{ title: "Equipo · Sports" }] }),
  component: TeamDetailPage,
});
