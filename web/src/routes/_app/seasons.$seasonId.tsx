import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";
import { SeasonPage } from "@/features/seasons/pages/season";

export const Route = createFileRoute("/_app/seasons/$seasonId")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Temporada · Sports" }] }),
  component: SeasonPage,
});
