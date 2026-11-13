import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";

import { DisciplineDetailPage } from "@/features/disciplines/pages/discipline";

export const Route = createFileRoute("/_app/disciplines/$disciplineId")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Disciplina · Sports" }] }),
  component: DisciplineDetailPage,
});
