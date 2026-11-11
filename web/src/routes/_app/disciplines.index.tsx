import { createFileRoute } from "@tanstack/react-router";

import { DisciplinesPage } from "@/features/disciplines/pages/disciplines";

export const Route = createFileRoute("/_app/disciplines/")({
  head: () => ({ meta: [{ title: "Disciplinas · Sports" }] }),
  component: DisciplinesPage,
});
