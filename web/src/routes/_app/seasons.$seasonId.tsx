import { createFileRoute } from "@tanstack/react-router";

import { SeasonPage } from "@/features/seasons/pages/season";

export const Route = createFileRoute("/_app/seasons/$seasonId")({
  head: () => ({ meta: [{ title: "Temporada · Sports" }] }),
  component: SeasonPage,
});
