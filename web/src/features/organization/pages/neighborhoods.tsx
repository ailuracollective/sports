import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { DataTable } from "@/components/app/data-table";
import { Hint } from "@/components/app/hint";
import { ListToolbar, Pagination, useListState } from "@/components/app/list-controls";
import {
  NamedResourceDialog,
  type NamedResourceInput,
} from "@/components/app/named-resource-dialog";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { lastPage, totalOf } from "@/lib/api/list";
import { neighborhoods, type NeighborhoodAttributes } from "../api";
import { organizationKeys } from "../queries";

export function NeighborhoodsPage() {
  const queryClient = useQueryClient();
  const [creating, setCreating] = useState(false);
  const state = useListState({ sort: "name" });
  const list = useQuery({
    queryKey: organizationKeys.neighborhoodList(state.query),
    queryFn: () => neighborhoods.list(state.query),
    placeholderData: keepPreviousData,
  });

  const create = useMutation({
    mutationFn: (values: NamedResourceInput) => neighborhoods.create(values),
    onSuccess: () => {
      setCreating(false);
      void queryClient.invalidateQueries({ queryKey: organizationKeys.neighborhoods });
    },
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Barrios"
        description="Las zonas a las que pertenece cada institución."
        actions={<Button onClick={() => setCreating(true)}>Nuevo barrio</Button>}
      />

      <ListToolbar
        state={state}
        busy={list.isFetching}
        filters={[{ field: "name", label: "Nombre" }]}
        sortOptions={[
          { value: "name", label: "Nombre" },
          { value: "-created_at", label: "Más recientes" },
        ]}
      />

      {list.error ? <ErrorNotice error={list.error} onRetry={() => list.refetch()} /> : null}
      {list.isPending ? <TableSkeleton /> : null}

      {list.data ? (
        <DataTable<NeighborhoodAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
          filtered={state.hasFilters}
          onClear={state.clearFilters}
          empty="Todavía no hay barrios."
          emptyHint="Un barrio agrupa geográficamente a las instituciones; los equipos pertenecen siempre a una institución."
          emptyAction={
            <Button size="sm" onClick={() => setCreating(true)}>
              Nuevo barrio
            </Button>
          }
          columns={[
            {
              header: "Nombre",
              cell: (row) => (
                <Link
                  to="/neighborhoods/$neighborhoodId"
                  params={{ neighborhoodId: row.id }}
                  className="inline-block max-w-md font-medium underline-offset-4 hover:underline"
                >
                  <Hint label={row.name} className="block truncate">
                    {row.name}
                  </Hint>
                </Link>
              ),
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

      <NamedResourceDialog
        open={creating}
        onOpenChange={setCreating}
        title="Nuevo barrio"
        description="El nombre se muestra en los equipos; la descripción es opcional."
        submitLabel="Crear barrio"
        isPending={create.isPending}
        error={create.error}
        onSubmit={(values) => create.mutate(values)}
      />
    </div>
  );
}
