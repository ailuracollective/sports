import { createFileRoute } from "@tanstack/react-router";

import { RulesetDetailPage } from "@/features/rulesets/pages/ruleset";

export const Route = createFileRoute("/_app/rulesets/$rulesetId")({
  head: () => ({ meta: [{ title: "Reglamento · Sports" }] }),
  component: RulesetDetailPage,
});
