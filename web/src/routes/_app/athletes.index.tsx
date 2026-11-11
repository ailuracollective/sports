import { createFileRoute } from "@tanstack/react-router";

import { AthletesPage } from "@/features/athletes/pages/athletes";

export const Route = createFileRoute("/_app/athletes/")({
  head: () => ({ meta: [{ title: "Deportistas · Sports" }] }),
  component: AthletesPage,
});
