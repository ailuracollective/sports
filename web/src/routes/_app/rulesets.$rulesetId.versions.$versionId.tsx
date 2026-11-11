import { createFileRoute } from "@tanstack/react-router";

import { RulesetVersionPage } from "@/features/rulesets/pages/version";

export const Route = createFileRoute("/_app/rulesets/$rulesetId/versions/$versionId")({
  head: () => ({ meta: [{ title: "Revisión · Sports" }] }),
  component: RulesetVersionPage,
});
