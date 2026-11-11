import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { DataTable } from "@/components/app/data-table";
import { ListToolbar, Pagination, useListState } from "@/components/app/list-controls";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";

import { lastPage, totalOf } from "@/lib/api/list";
import { seasons, type SeasonAttributes } from "../api";
import { seasonKeys } from "../queries";

export function SeasonsPage() {
  const state = useListState({ sort: "name" });
  const list = useQuery({
    queryKey: seasonKeys.list(state.query),
    queryFn: () => seasons.list(state.query),
    placeholderData: keepPreviousData,
  });

  return (
    <div className="space-y-6">
      <PageHeader title="Temporadas" description="Temporadas y su fecha de referencia de edad." />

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
        <>
          <DataTable<SeasonAttributes & { id: string }>
            rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
            getKey={(row) => row.id}
            filtered={state.hasFilters}
            onClear={state.clearFilters}
            empty="Todavía no hay temporadas."
            columns={[
              {
                header: "Nombre",
                cell: (row) => (
                  <Link
                    to="/seasons/$seasonId"
                    params={{ seasonId: row.id }}
                    className="font-medium underline-offset-4 hover:underline"
                  >
                    {row.name}
                  </Link>
                ),
              },
              {
                header: "Fecha de referencia",
                cell: (row) => row.age_reference_date,
              },
            ]}
          />
          <Pagination
            page={state.page}
            last={lastPage(list.data)}
            total={totalOf(list.data)}
            onPage={state.setPage}
          />
        </>
      ) : null}
    </div>
  );
}
