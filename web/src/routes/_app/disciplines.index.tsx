import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";

import { DisciplinesPage } from "@/features/disciplines/pages/disciplines";

export const Route = createFileRoute("/_app/disciplines/")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Disciplinas · Sports" }] }),
  component: DisciplinesPage,
});
