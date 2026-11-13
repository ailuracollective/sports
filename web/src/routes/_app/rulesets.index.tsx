import { createFileRoute } from "@tanstack/react-router";

import { parseListSearch } from "@/components/app/list-search";

import { RulesetsPage } from "@/features/rulesets/pages/rulesets";

export const Route = createFileRoute("/_app/rulesets/")({
  validateSearch: parseListSearch,
  component: RulesetsPage,
});
