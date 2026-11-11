import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { HugeiconsIcon, type IconSvgElement } from "@hugeicons/react";
import {
  Analytics01Icon,
  ArrowRight01Icon,
  Book02Icon,
  Building03Icon,
  Folder01Icon,
  Home09Icon,
  ServerStack01Icon,
} from "@hugeicons/core-free-icons";

import { ErrorNotice, PageHeader, isForbidden, surfaceClass } from "@/components/app/page";
import { Hint } from "@/components/app/hint";
import { Badge } from "@/components/shadcn/badge";
import { Button } from "@/components/shadcn/button";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from "@/components/shadcn/empty";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemTitle,
} from "@/components/shadcn/item";
import { Skeleton } from "@/components/shadcn/skeleton";
import { capabilities } from "@/features/capabilities/api";
import { capabilityKeys } from "@/features/capabilities/queries";
import { disciplines } from "@/features/disciplines/api";
import { disciplineKeys } from "@/features/disciplines/queries";
import { institutions, neighborhoods } from "@/features/organization/api";
import { organizationKeys } from "@/features/organization/queries";
import { rulesets, type RulesetAttributes } from "@/features/rulesets/api";
import { rulesetKeys } from "@/features/rulesets/queries";
import { useHealth } from "@/features/settings/queries";
import { totalOf } from "@/lib/api/list";
import type { Collection } from "@/lib/api/jsonapi";
import { formatDate, formatState } from "@/lib/format";
import { needsAttention } from "../ruleset-status";

const countQuery = { page: 1, size: 10 } as const;
const recentQuery = { page: 1, size: 10, sort: "-created_at" } as const;
const RECENT_LIMIT = 5;

const healthLabels: Record<string, string> = {
  ok: "Disponible",
  degraded: "Degradado",
  down: "No disponible",
};

function healthTone(status: string | undefined) {
  if (status === "down") return "bg-destructive";
  if (status === "degraded") return "bg-warning";
  return "bg-success";
}

function Count({ query }: { query: { data?: Collection<unknown> } }) {
  const total = query.data ? totalOf(query.data) : undefined;
  return <span className="text-muted-foreground text-sm tabular-nums">{total ?? "—"}</span>;
}

function SummaryItem({
  to,
  label,
  icon,
  query,
}: {
  to: "/disciplines" | "/capabilities" | "/rulesets" | "/institutions" | "/neighborhoods";
  label: string;
  icon: IconSvgElement;
  query: { isPending: boolean; isError: boolean; error: unknown; data?: Collection<unknown> };
}) {
  return (
    <Item render={<Link to={to} />} className="hover:bg-muted/50 rounded-none">
      <ItemContent>
        <ItemTitle className="flex items-center gap-2">
          <HugeiconsIcon
            icon={icon}
            strokeWidth={2}
            className="text-muted-foreground size-4"
            aria-hidden="true"
          />
          {label}
        </ItemTitle>
      </ItemContent>
      <ItemActions>
        {query.isPending ? <Skeleton className="h-4 w-6" /> : <Count query={query} />}
        {isForbidden(query.error) ? (
          <Badge variant="outline">restringido</Badge>
        ) : query.isError ? (
          <Badge variant="destructive">error</Badge>
        ) : (
          <HugeiconsIcon
            icon={ArrowRight01Icon}
            strokeWidth={2}
            className="text-muted-foreground size-4"
            aria-hidden="true"
          />
        )}
      </ItemActions>
    </Item>
  );
}

function SummarySection({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <section className="space-y-3">
      <h2 className="text-sm font-medium">{label}</h2>
      <ItemGroup className={`${surfaceClass} divide-y gap-0`}>{children}</ItemGroup>
    </section>
  );
}

function RecentRuleset({ ruleset }: { ruleset: { id: string; attributes: RulesetAttributes } }) {
  const versions = useQuery({
    queryKey: rulesetKeys.versionList(ruleset.id, { page: 1, size: 10, sort: "-revision" }),
    queryFn: () => rulesets.versions(ruleset.id, { page: 1, size: 10, sort: "-revision" }),
    retry: false,
  });

  const latestVersion = versions.data?.data[0];
  const latest = latestVersion?.attributes;
  const pending = needsAttention(latest?.state);

  const body = (
    <>
      <ItemContent className="min-w-0">
        <ItemTitle className="w-full min-w-0">
          <Hint label={ruleset.attributes.name} className="block max-w-full truncate">
            {ruleset.attributes.name}
          </Hint>
        </ItemTitle>
        <ItemDescription className="font-mono text-xs">{ruleset.attributes.code}</ItemDescription>
      </ItemContent>
      <ItemActions>
        {versions.isPending ? (
          <Skeleton className="h-5 w-24" />
        ) : versions.isError ? (
          <Badge variant="outline">restringido</Badge>
        ) : latest ? (
          <Badge
            variant={
              latest.state === "published"
                ? "default"
                : latest.state === "validated"
                  ? "secondary"
                  : "outline"
            }
          >
            #{latest.revision} · {formatState(latest.state)}
          </Badge>
        ) : (
          <Badge variant="outline">Sin revisiones</Badge>
        )}
        {latest ? (
          <span className="text-muted-foreground hidden text-xs tabular-nums sm:inline">
            {formatDate(latest.updated_at)}
          </span>
        ) : null}
        <HugeiconsIcon
          icon={ArrowRight01Icon}
          strokeWidth={2}
          className="text-muted-foreground size-4"
          aria-hidden="true"
        />
      </ItemActions>
    </>
  );

  // A revision still in draft or validated is the next thing to do, so the row
  // opens it directly; otherwise it opens the ruleset, where work starts.
  if (latestVersion && pending) {
    return (
      <Item
        render={
          <Link
            to="/rulesets/$rulesetId/versions/$versionId"
            params={{ rulesetId: ruleset.id, versionId: latestVersion.id }}
          />
        }
        className="hover:bg-muted/50 rounded-none"
      >
        {body}
      </Item>
    );
  }

  return (
    <Item
      render={<Link to="/rulesets/$rulesetId" params={{ rulesetId: ruleset.id }} />}
      className="hover:bg-muted/50 rounded-none"
    >
      {body}
    </Item>
  );
}

export function OverviewPage() {
  const recent = useQuery({
    queryKey: rulesetKeys.list(recentQuery),
    queryFn: () => rulesets.list(recentQuery),
    retry: false,
  });
  const disciplineList = useQuery({
    queryKey: disciplineKeys.list(countQuery),
    queryFn: () => disciplines.list(countQuery),
    retry: false,
  });
  const capabilityList = useQuery({
    queryKey: capabilityKeys.list(countQuery),
    queryFn: () => capabilities.list(countQuery),
    retry: false,
  });
  const institutionList = useQuery({
    queryKey: organizationKeys.institutionList(countQuery),
    queryFn: () => institutions.list(countQuery),
    retry: false,
  });
  const neighborhoodList = useQuery({
    queryKey: organizationKeys.neighborhoodList(countQuery),
    queryFn: () => neighborhoods.list(countQuery),
    retry: false,
  });
  const health = useHealth();

  const shown = recent.data?.data.slice(0, RECENT_LIMIT) ?? [];
  const recentTotal = recent.data ? totalOf(recent.data) : undefined;
  const status = health.data?.data.attributes.status;

  return (
    <div className="space-y-8">
      <PageHeader
        title="Resumen"
        description="El estado de los reglamentos y del catálogo, y lo que espera tu atención."
        actions={<Button render={<Link to="/rulesets/new" />}>Nuevo reglamento</Button>}
      />

      <section className="space-y-3">
        <div className="space-y-1">
          <div className="flex flex-wrap items-baseline justify-between gap-2">
            <h2 className="text-sm font-medium">Reglamentos recientes</h2>
            <Link
              to="/rulesets"
              className="text-muted-foreground hover:text-foreground text-xs underline-offset-4 hover:underline"
            >
              Ver todos{recentTotal !== undefined ? ` (${recentTotal})` : ""}
            </Link>
          </div>
          <p className="text-muted-foreground text-xs">
            Los últimos reglamentos y el estado de su revisión más reciente.
          </p>
        </div>

        {recent.error ? (
          <ErrorNotice error={recent.error} onRetry={() => recent.refetch()} />
        ) : null}

        {recent.isPending ? (
          <div className={`${surfaceClass} divide-y`}>
            {Array.from({ length: 3 }, (_, index) => (
              <div key={index} className="px-4 py-3.5">
                <Skeleton className="h-4 w-48 max-w-full" />
              </div>
            ))}
          </div>
        ) : null}

        {recent.data && shown.length > 0 ? (
          <ItemGroup className={`${surfaceClass} divide-y gap-0`}>
            {shown.map((ruleset) => (
              <RecentRuleset key={ruleset.id} ruleset={ruleset} />
            ))}
          </ItemGroup>
        ) : null}

        {recent.data && shown.length === 0 ? (
          <Empty className="border border-dashed p-10">
            <EmptyHeader>
              <EmptyTitle className="text-base">Todavía no hay reglamentos.</EmptyTitle>
              <EmptyDescription>
                Cada reglamento es una identidad de regulación con sus revisiones.
              </EmptyDescription>
            </EmptyHeader>
            <EmptyContent>
              <Button size="sm" render={<Link to="/rulesets/new" />}>
                Nuevo reglamento
              </Button>
            </EmptyContent>
          </Empty>
        ) : null}
      </section>

      <div className="grid items-start gap-6 md:grid-cols-3">
        <SummarySection label="Catálogo">
          <SummaryItem
            to="/disciplines"
            label="Disciplinas"
            icon={Folder01Icon}
            query={disciplineList}
          />
          <SummaryItem
            to="/capabilities"
            label="Capacidades"
            icon={Analytics01Icon}
            query={capabilityList}
          />
          <SummaryItem to="/rulesets" label="Reglamentos" icon={Book02Icon} query={recent} />
        </SummarySection>

        <SummarySection label="Organización">
          <SummaryItem
            to="/institutions"
            label="Instituciones"
            icon={Building03Icon}
            query={institutionList}
          />
          <SummaryItem
            to="/neighborhoods"
            label="Barrios"
            icon={Home09Icon}
            query={neighborhoodList}
          />
        </SummarySection>

        <SummarySection label="Sistema">
          <Item render={<Link to="/settings/api" />} className="hover:bg-muted/50 rounded-none">
            <ItemContent>
              <ItemTitle className="flex items-center gap-2">
                <HugeiconsIcon
                  icon={ServerStack01Icon}
                  strokeWidth={2}
                  className="text-muted-foreground size-4"
                  aria-hidden="true"
                />
                API
              </ItemTitle>
            </ItemContent>
            <ItemActions>
              {health.isPending ? (
                <Skeleton className="h-4 w-24" />
              ) : (
                <span className="flex items-center gap-2 text-sm">
                  <span
                    aria-hidden="true"
                    className={`size-2 rounded-full ${
                      health.isError ? "bg-destructive" : healthTone(status)
                    }`}
                  />
                  {health.isError
                    ? "Sin respuesta"
                    : status
                      ? (healthLabels[status] ?? status)
                      : "Comprobando"}
                </span>
              )}
              <HugeiconsIcon
                icon={ArrowRight01Icon}
                strokeWidth={2}
                className="text-muted-foreground size-4"
                aria-hidden="true"
              />
            </ItemActions>
          </Item>
        </SummarySection>
      </div>
    </div>
  );
}
