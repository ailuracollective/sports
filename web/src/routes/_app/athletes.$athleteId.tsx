import { createFileRoute } from "@tanstack/react-router";

import { AthleteDetailPage } from "@/features/athletes/pages/athlete";

export const Route = createFileRoute("/_app/athletes/$athleteId")({
  head: () => ({ meta: [{ title: "Deportista · Sports" }] }),
  component: AthleteDetailPage,
});
