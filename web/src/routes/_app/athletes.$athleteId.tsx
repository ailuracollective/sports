import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";
import { AthleteDetailPage } from "@/features/athletes/pages/athlete";

export const Route = createFileRoute("/_app/athletes/$athleteId")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Jugador · Sports" }] }),
  component: AthleteDetailPage,
});
