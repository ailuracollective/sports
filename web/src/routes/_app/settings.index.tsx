import { createFileRoute } from "@tanstack/react-router";

import { SettingsPage } from "@/features/settings/pages/settings";

export const Route = createFileRoute("/_app/settings/")({
  head: () => ({ meta: [{ title: "Registro · Sports" }] }),
  component: SettingsPage,
});
