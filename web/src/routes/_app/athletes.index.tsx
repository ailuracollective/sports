import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";
import { AthletesPage } from "@/features/athletes/pages/athletes";

export const Route = createFileRoute("/_app/athletes/")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Jugadores · Sports" }] }),
  component: AthletesPage,
});
