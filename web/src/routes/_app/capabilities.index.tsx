import { createFileRoute } from "@tanstack/react-router";

import { CapabilitiesPage } from "@/features/capabilities/pages/capabilities";

export const Route = createFileRoute("/_app/capabilities/")({
  head: () => ({ meta: [{ title: "Capacidades · Sports" }] }),
  component: CapabilitiesPage,
});
