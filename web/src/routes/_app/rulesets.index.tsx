import { createFileRoute } from "@tanstack/react-router";

import { RulesetsPage } from "@/features/rulesets/pages/rulesets";

export const Route = createFileRoute("/_app/rulesets/")({
  component: RulesetsPage,
});
