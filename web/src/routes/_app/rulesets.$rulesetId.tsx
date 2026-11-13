import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";

import { RulesetDetailPage } from "@/features/rulesets/pages/ruleset";

export const Route = createFileRoute("/_app/rulesets/$rulesetId")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Reglamento · Sports" }] }),
  component: RulesetDetailPage,
});
