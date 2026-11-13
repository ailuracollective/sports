import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";
import { ChampionshipsPage } from "@/features/seasons/pages/championships";

export const Route = createFileRoute("/_app/championships/")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Campeonatos · Sports" }] }),
  component: ChampionshipsPage,
});
