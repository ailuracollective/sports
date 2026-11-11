import { createFileRoute } from "@tanstack/react-router";

import { DisciplineDetailPage } from "@/features/disciplines/pages/discipline";

export const Route = createFileRoute("/_app/disciplines/$disciplineId")({
  head: () => ({ meta: [{ title: "Disciplina · Sports" }] }),
  component: DisciplineDetailPage,
});
