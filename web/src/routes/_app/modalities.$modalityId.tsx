import { createFileRoute } from "@tanstack/react-router";

import { ModalityDetailPage } from "@/features/disciplines/pages/modality";

export const Route = createFileRoute("/_app/modalities/$modalityId")({
  head: () => ({ meta: [{ title: "Modalidad · Sports" }] }),
  component: ModalityDetailPage,
});
