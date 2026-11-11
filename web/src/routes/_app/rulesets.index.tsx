import { useQuery } from "@tanstack/react-query";
import { Link, createFileRoute } from "@tanstack/react-router";

import { DataTable } from "@/components/app/data-table";
import { Hint } from "@/components/app/hint";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { queryKeys } from "@/lib/api/queries";
import type { RulesetAttributes } from "@/lib/api/resources";
import { rulesets } from "@/lib/api/resources";
import { formatDate } from "@/lib/format";

export const Route = createFileRoute("/_app/rulesets/")({
  component: RulesetsPage,
});

function RulesetsPage() {
  const list = useQuery({ queryKey: queryKeys.rulesets, queryFn: rulesets.list });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Reglamentos"
        description="Cada reglamento es una identidad de regulación con sus versiones. El código es inmutable y único dentro de su modalidad."
        actions={<Button render={<Link to="/rulesets/new" />}>Nuevo reglamento</Button>}
      />

      {list.error ? <ErrorNotice error={list.error} onRetry={() => list.refetch()} /> : null}
      {list.isPending ? <TableSkeleton /> : null}

      {list.data ? (
        <DataTable<RulesetAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
          empty="Todavía no hay reglamentos."
          emptyHint="Crea uno desde una modalidad y añádele una versión con sus capacidades."
          emptyAction={
            <Button size="sm" render={<Link to="/rulesets/new" />}>
              Nuevo reglamento
            </Button>
          }
          columns={[
            {
              header: "Nombre",
              cell: (row) => (
                <Link
                  to="/rulesets/$rulesetId"
                  params={{ rulesetId: row.id }}
                  className="inline-block max-w-md font-medium underline-offset-4 hover:underline"
                >
                  <Hint label={row.name} className="block truncate">
                    {row.name}
                  </Hint>
                </Link>
              ),
            },
            {
              header: "Código",
              cell: (row) => <span className="font-mono text-xs">{row.code}</span>,
            },
            {
              header: "Descripción",
              cell: (row) => (
                <Hint
                  label={row.description || undefined}
                  className="text-muted-foreground block max-w-md truncate"
                >
                  {row.description || "—"}
                </Hint>
              ),
            },
            {
              header: "Actualizado",
              cell: (row) => (
                <span className="text-muted-foreground text-xs">{formatDate(row.updated_at)}</span>
              ),
              className: "w-32",
            },
          ]}
        />
      ) : null}
    </div>
  );
}
