import { keepPreviousData, useQuery } from "@tanstack/react-query";

import { DataTable } from "@/components/app/data-table";
import { Hint } from "@/components/app/hint";
import { ListToolbar, Pagination, useListSearch } from "@/components/app/list-controls";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { lastPage, totalOf } from "@/lib/api/list";
import { formatParameterType } from "@/lib/format";
import { capabilities, type CapabilityAttributes } from "../api";
import { capabilityKeys } from "../queries";

export function CapabilitiesPage() {
  const state = useListSearch({ filterFields: { code: "code" } });
  const list = useQuery({
    queryKey: capabilityKeys.list(state.query),
    queryFn: () => capabilities.list(state.query),
    placeholderData: keepPreviousData,
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Capacidades"
        description="Definiciones que pertenecen al código de la API. Las revisiones de reglamentos eligen de este catálogo; aquí no se puede editar nada."
      />

      <ListToolbar
        state={state}
        busy={list.isFetching}
        filters={[
          { field: "name", label: "Nombre" },
          { field: "code", label: "Código" },
        ]}
      />

      {list.error ? <ErrorNotice error={list.error} onRetry={() => list.refetch()} /> : null}
      {list.isPending ? <TableSkeleton rows={4} /> : null}

      {list.data ? (
        <DataTable<CapabilityAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
          filtered={state.hasFilters}
          onClear={state.clearFilters}
          empty="No hay capacidades registradas."
          emptyHint="Las capacidades se definen en el código de la API, no en esta aplicación."
          columns={[
            {
              header: "Código",
              cell: (row) => (
                <Hint label={row.id} className="block max-w-xs truncate font-mono text-xs">
                  {row.id}
                </Hint>
              ),
            },
            {
              header: "Nombre",
              cell: (row) => (
                <div className="max-w-md">
                  <Hint label={row.name} className="block truncate">
                    {row.name}
                  </Hint>
                  {row.description ? (
                    <Hint
                      label={row.description}
                      className="text-muted-foreground block truncate text-xs"
                    >
                      {row.description}
                    </Hint>
                  ) : null}
                </div>
              ),
            },
            {
              header: "Versión",
              cell: (row) => <Badge variant="secondary">v{row.version}</Badge>,
              className: "w-auto sm:w-24",
            },
            {
              header: "Parámetros",
              cell: (row) =>
                row.parameters.length === 0 ? (
                  <span className="text-muted-foreground text-sm">Ninguno</span>
                ) : (
                  <div className="flex flex-wrap gap-1">
                    {row.parameters.map((parameter) => (
                      <Badge key={parameter.name} variant="outline" className="font-mono text-xs">
                        {parameter.name}: {formatParameterType(parameter.type)}
                        {parameter.required ? "*" : ""}
                      </Badge>
                    ))}
                  </div>
                ),
              className: "hidden md:table-cell",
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
