import { createFileRoute } from "@tanstack/react-router";

import { NewRulesetPage } from "@/features/rulesets/pages/new-ruleset";

export const Route = createFileRoute("/_app/rulesets/new")({
  head: () => ({ meta: [{ title: "Nuevo reglamento · Sports" }] }),
  component: NewRulesetPage,
});
