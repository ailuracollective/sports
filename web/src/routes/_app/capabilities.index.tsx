import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";

import { CapabilitiesPage } from "@/features/capabilities/pages/capabilities";

export const Route = createFileRoute("/_app/capabilities/")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Capacidades · Sports" }] }),
  component: CapabilitiesPage,
});
