import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";

import { RulesetVersionPage } from "@/features/rulesets/pages/version";

export const Route = createFileRoute("/_app/rulesets/$rulesetId/versions/$versionId")({
  validateSearch: parseListSearch,
  head: () => ({ meta: [{ title: "Revisión · Sports" }] }),
  component: RulesetVersionPage,
});
