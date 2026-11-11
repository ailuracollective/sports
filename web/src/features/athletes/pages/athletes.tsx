import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { DataTable } from "@/components/app/data-table";
import { Hint } from "@/components/app/hint";
import { ListToolbar, Pagination, useListState } from "@/components/app/list-controls";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { lastPage, totalOf } from "@/lib/api/list";
import { formatCalendarDate } from "@/lib/format";
import { athletes, type AthleteAttributes } from "../api";
import { AthleteDialog, type AthleteInput } from "../components/athlete-dialog";
import { athleteKeys } from "../queries";

export function AthletesPage() {
  const queryClient = useQueryClient();
  const [creating, setCreating] = useState(false);
  const state = useListState({ sort: "name" });
  const list = useQuery({
    queryKey: athleteKeys.athleteList(state.query),
    queryFn: () => athletes.list(state.query),
    placeholderData: keepPreviousData,
  });

  const create = useMutation({
    mutationFn: (values: AthleteInput) => athletes.create(values),
    onSuccess: () => {
      setCreating(false);
      void queryClient.invalidateQueries({ queryKey: athleteKeys.athletes });
    },
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Deportistas"
        description="Las identidades que se reutilizan en cada temporada. Abre una ficha para ver su institución actual y su historial."
        actions={<Button onClick={() => setCreating(true)}>Nuevo deportista</Button>}
      />

      <ListToolbar
        state={state}
        busy={list.isFetching}
        filters={[
          { field: "name", label: "Nombre" },
          { field: "document_number", label: "Cédula" },
        ]}
        sortOptions={[
          { value: "name", label: "Nombre" },
          { value: "document_number", label: "Cédula" },
          { value: "birth_date", label: "Fecha de nacimiento" },
          { value: "-created_at", label: "Más recientes" },
        ]}
      />

      {list.error ? <ErrorNotice error={list.error} onRetry={() => list.refetch()} /> : null}
      {list.isPending ? <TableSkeleton /> : null}

      {list.data ? (
        <DataTable<AthleteAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
          filtered={state.hasFilters}
          onClear={state.clearFilters}
          empty="Todavía no hay deportistas."
          emptyHint="Registra la primera identidad para afiliarla a una institución y reutilizarla en cada temporada."
          emptyAction={
            <Button size="sm" onClick={() => setCreating(true)}>
              Nuevo deportista
            </Button>
          }
          columns={[
            {
              header: "Nombre",
              cell: (row) => (
                <Link
                  to="/athletes/$athleteId"
                  params={{ athleteId: row.id }}
                  className="inline-block max-w-md font-medium underline-offset-4 hover:underline"
                >
                  <Hint label={row.name} className="block truncate">
                    {row.name}
                  </Hint>
                </Link>
              ),
            },
            {
              header: "Cédula",
              cell: (row) => (
                <span className="tabular-nums">
                  {row.document_number}
                  {row.foreigner ? (
                    <span className="text-muted-foreground ml-2 text-xs">Extranjero</span>
                  ) : null}
                </span>
              ),
              className: "hidden sm:table-cell sm:w-56",
            },
            {
              header: "Fecha de nacimiento",
              cell: (row) => (
                <span className="tabular-nums">{formatCalendarDate(row.birth_date)}</span>
              ),
              className: "hidden md:table-cell md:w-48",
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

      <AthleteDialog
        open={creating}
        onOpenChange={setCreating}
        title="Nuevo deportista"
        description="La identidad se conserva entre temporadas; la afiliación se registra después."
        submitLabel="Registrar deportista"
        isPending={create.isPending}
        error={create.error}
        onSubmit={(values) => create.mutate(values)}
      />
    </div>
  );
}
