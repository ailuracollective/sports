import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { DataTable } from "@/components/app/data-table";
import { Hint } from "@/components/app/hint";
import { ListToolbar, Pagination, useListSearch } from "@/components/app/list-controls";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
import { StatusBadge } from "@/components/app/status-badge";
import { Button } from "@/components/shadcn/button";
import { lastPage, totalOf } from "@/lib/api/list";
import { institutions, neighborhoods, type InstitutionAttributes } from "../api";
import { InstitutionDialog, type InstitutionDialogValues } from "../components/institution-dialog";
import { relationshipId } from "../relationships";
import { organizationKeys } from "../queries";

export function InstitutionsPage() {
  const queryClient = useQueryClient();
  const [creating, setCreating] = useState(false);
  const state = useListSearch({ sort: "name" });
  const list = useQuery({
    queryKey: organizationKeys.institutionList(state.query),
    queryFn: () => institutions.list(state.query),
    placeholderData: keepPreviousData,
  });
  const neighborhoodList = useQuery({
    queryKey: organizationKeys.allNeighborhoods,
    queryFn: neighborhoods.all,
  });

  const create = useMutation({
    mutationFn: (values: InstitutionDialogValues) =>
      institutions.create({
        name: values.name,
        description: values.description,
        neighborhood_id: values.neighborhoodId,
      }),
    onSuccess: () => {
      setCreating(false);
      void queryClient.invalidateQueries({ queryKey: organizationKeys.institutions });
    },
  });

  const neighborhoodNames = new Map(
    neighborhoodList.data?.data.map((item) => [item.id, item.attributes.name]) ?? [],
  );
  const neighborhoodOptions =
    neighborhoodList.data?.data.map((item) => ({
      id: item.id,
      name: item.attributes.name,
    })) ?? [];
  const noNeighborhoods = neighborhoodList.data?.data.length === 0;
  const canCreate = !neighborhoodList.isPending && !noNeighborhoods;

  return (
    <div className="space-y-6">
      <PageHeader
        title="Instituciones"
        description="Las organizaciones propietarias de equipos. Una institución puede tener varios equipos, pero cada equipo pertenece a una sola."
        actions={
          <Button disabled={!canCreate} onClick={() => setCreating(true)}>
            Nueva institución
          </Button>
        }
      />

      {noNeighborhoods ? (
        <p className="text-muted-foreground text-sm">
          Necesitas al menos un barrio antes de crear una institución.{" "}
          <Link to="/neighborhoods" className="underline underline-offset-4">
            Crea el primero
          </Link>
          .
        </p>
      ) : null}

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
        <DataTable<InstitutionAttributes & { id: string; neighborhoodId?: string }>
          rows={list.data.data.map((item) => ({
            ...item.attributes,
            id: item.id,
            neighborhoodId: relationshipId(item.relationships, "neighborhood"),
          }))}
          getKey={(row) => row.id}
          filtered={state.hasFilters}
          onClear={state.clearFilters}
          empty="Todavía no hay instituciones."
          emptyHint="Una institución es la propietaria de equipos, como un club o una escuela."
          emptyAction={
            <Button size="sm" disabled={!canCreate} onClick={() => setCreating(true)}>
              Nueva institución
            </Button>
          }
          columns={[
            {
              header: "Nombre",
              cell: (row) => (
                <Link
                  to="/institutions/$institutionId"
                  params={{ institutionId: row.id }}
                  className="inline-block max-w-md font-medium underline-offset-4 hover:underline"
                >
                  <Hint label={row.name} className="block truncate">
                    {row.name}
                  </Hint>
                </Link>
              ),
            },
            {
              header: "Barrio",
              cell: (row) =>
                row.neighborhoodId ? (
                  (neighborhoodNames.get(row.neighborhoodId) ?? "—")
                ) : (
                  <span className="text-muted-foreground">Sin barrio</span>
                ),
              className: "hidden sm:table-cell",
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
              className: "hidden md:table-cell",
            },
            {
              header: "Estado",
              cell: (row) => (
                <StatusBadge active={row.active} activeLabel="Activa" inactiveLabel="Inactiva" />
              ),
              className: "w-auto sm:w-28",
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

      <InstitutionDialog
        open={creating}
        onOpenChange={setCreating}
        title="Nueva institución"
        description="La institución será la propietaria de sus equipos y pertenecerá a un barrio."
        neighborhoods={neighborhoodOptions}
        submitLabel="Crear institución"
        isPending={create.isPending}
        error={create.error}
        onSubmit={(values) => create.mutate(values)}
      />
    </div>
  );
}
