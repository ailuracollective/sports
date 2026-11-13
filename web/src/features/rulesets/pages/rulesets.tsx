import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { DataTable } from "@/components/app/data-table";
import { Hint } from "@/components/app/hint";
import { ListToolbar, Pagination, useListSearch } from "@/components/app/list-controls";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { lastPage, totalOf } from "@/lib/api/list";
import { formatDate } from "@/lib/format";
import { rulesets, type RulesetAttributes } from "../api";
import { rulesetKeys } from "../queries";

export function RulesetsPage() {
  const state = useListSearch({ sort: "name", filterFields: { code: "code" } });
  const list = useQuery({
    queryKey: rulesetKeys.list(state.query),
    queryFn: () => rulesets.list(state.query),
    placeholderData: keepPreviousData,
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Reglamentos"
        description="Cada reglamento es una identidad de regulación con sus versiones. El código es inmutable y único dentro de su modalidad."
        actions={<Button render={<Link to="/rulesets/new" />}>Nuevo reglamento</Button>}
      />

      <ListToolbar
        state={state}
        busy={list.isFetching}
        filters={[
          { field: "name", label: "Nombre" },
          { field: "code", label: "Código" },
        ]}
        sortOptions={[
          { value: "name", label: "Nombre" },
          { value: "code", label: "Código" },
          { value: "-created_at", label: "Más recientes" },
        ]}
      />

      {list.error ? <ErrorNotice error={list.error} onRetry={() => list.refetch()} /> : null}
      {list.isPending ? <TableSkeleton /> : null}

      {list.data ? (
        <DataTable<RulesetAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
          filtered={state.hasFilters}
          onClear={state.clearFilters}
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
              className: "hidden sm:table-cell",
            },
            {
              header: "Actualizado",
              cell: (row) => (
                <span className="text-muted-foreground text-xs">{formatDate(row.updated_at)}</span>
              ),
              className: "hidden w-32 md:table-cell",
            },
          ]}
        />
      ) : null}

      {list.data ? (
        <Pagination
          page={state.page}
          last={lastPage(list.data)}
          total={totalOf(list.data)}
          onPage={state.setPage}
        />
      ) : null}
    </div>
  );
}
