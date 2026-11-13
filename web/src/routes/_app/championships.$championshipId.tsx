import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";
import { ChampionshipPage } from "@/features/seasons/pages/championship";

export const Route = createFileRoute("/_app/championships/$championshipId")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Campeonato · Sports" }] }),
  component: ChampionshipPage,
});
