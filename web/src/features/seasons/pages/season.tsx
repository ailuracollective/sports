import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { useParams } from "@tanstack/react-router";

import { DataTable } from "@/components/app/data-table";
import { ListToolbar, Pagination, useListState } from "@/components/app/list-controls";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";

import { lastPage, totalOf } from "@/lib/api/list";
import { seasons, championships, type ChampionshipAttributes } from "../api";
import { seasonKeys } from "../queries";

export function SeasonPage() {
  const { seasonId } = useParams({ from: "/_app/seasons/$seasonId" });
  const season = useQuery({
    queryKey: seasonKeys.detail(seasonId),
    queryFn: () => seasons.get(seasonId),
  });
  const state = useListState({ sort: "name" });
  const list = useQuery({
    queryKey: ["championships", seasonId, state.query],
    queryFn: () => championships.list(seasonId, state.query),
    placeholderData: keepPreviousData,
  });
  return (
    <div className="space-y-6">
      <PageHeader
        title={season.data?.data.attributes.name ?? "Temporada"}
        description="Campeonatos de la temporada."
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
        <>
          <DataTable<ChampionshipAttributes & { id: string }>
            rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
            getKey={(row) => row.id}
            filtered={state.hasFilters}
            onClear={state.clearFilters}
            empty="Todavía no hay campeonatos."
            columns={[
              {
                header: "Nombre",
                cell: (row) => row.name,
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
