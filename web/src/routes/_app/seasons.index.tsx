import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";
import { SeasonsPage } from "@/features/seasons/pages/seasons";

export const Route = createFileRoute("/_app/seasons/")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Temporadas · Sports" }] }),
  component: SeasonsPage,
});
