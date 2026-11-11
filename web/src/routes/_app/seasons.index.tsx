import { createFileRoute } from "@tanstack/react-router";

import { SeasonsPage } from "@/features/seasons/pages/seasons";

export const Route = createFileRoute("/_app/seasons/")({
  head: () => ({ meta: [{ title: "Temporadas · Sports" }] }),
  component: SeasonsPage,
});
