import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import { TrophyIcon } from "@hugeicons/core-free-icons";
import { useState } from "react";

import { DataTable } from "@/components/app/data-table";
import { ListToolbar, Pagination, useListSearch } from "@/components/app/list-controls";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { lastPage, totalOf } from "@/lib/api/list";
import { relationshipId } from "@/lib/api/jsonapi";
import { formatDate } from "@/lib/format";
import { championships, seasons, type ChampionshipAttributes } from "../api";
import { ChampionshipSheet } from "../components/championship-sheet";
import { seasonKeys } from "../queries";

type ChampionshipRow = ChampionshipAttributes & { id: string; seasonId?: string };

export function ChampionshipsPage() {
  const [creating, setCreating] = useState(false);
  const state = useListSearch({
    sort: "-created_at",
    filterFields: { season: "season_id", status: "has_competitions" },
  });

  const list = useQuery({
    queryKey: seasonKeys.championshipList(state.query),
    queryFn: () => championships.listAll(state.query),
    placeholderData: keepPreviousData,
  });
  const seasonList = useQuery({
    queryKey: seasonKeys.list({ page: 1, size: 100, sort: "name" }),
    queryFn: () => seasons.list({ page: 1, size: 100, sort: "name" }),
  });

  const seasonOptions =
    seasonList.data?.data.map((item) => ({ id: item.id, name: item.attributes.name })) ?? [];
  const seasonNames = new Map(seasonOptions.map((season) => [season.id, season.name]));

  const rows: ChampionshipRow[] =
    list.data?.data.map((item) => ({
      ...item.attributes,
      id: item.id,
      seasonId: relationshipId(item.relationships, "season"),
    })) ?? [];

  return (
    <div className="space-y-5">
      <PageHeader
        title="Campeonatos"
        meta={
          list.data
            ? `${String(totalOf(list.data) ?? rows.length).padStart(2, "0")} · REGISTRO`
            : "REGISTRO"
        }
        description="Los torneos de la temporada y las competiciones que fijan su reglamento. Cada competición conserva la revisión con la que se jugó."
        actions={
          <Button onClick={() => setCreating(true)}>
            <HugeiconsIcon icon={TrophyIcon} strokeWidth={2} />
            Nuevo campeonato
          </Button>
        }
      />

      <ListToolbar
        state={state}
        busy={list.isFetching}
        filters={[{ field: "name", label: "Buscar", placeholder: "Nombre del campeonato" }]}
        selects={[
          {
            label: "Temporada",
            value: (state.query.filter?.["season_id"] as string | undefined) ?? "",
            placeholder: "Todas las temporadas",
            options: [
              { value: "", label: "Todas las temporadas" },
              ...seasonOptions.map((season) => ({ value: season.id, label: season.name })),
            ],
            onChange: (value) => state.setParam("season", value || undefined),
          },
          {
            label: "Estado",
            value: (state.query.filter?.["has_competitions"] as string | undefined) ?? "",
            placeholder: "Todos los estados",
            options: [
              { value: "", label: "Todos los estados" },
              { value: "true", label: "Con competiciones" },
              { value: "false", label: "Sin competiciones" },
            ],
            onChange: (value) => state.setParam("status", value || undefined),
          },
        ]}
        sortOptions={[
          { value: "-created_at", label: "Más recientes" },
          { value: "name", label: "Nombre" },
          { value: "created_at", label: "Más antiguos" },
        ]}
      />

      {list.error ? <ErrorNotice error={list.error} onRetry={() => list.refetch()} /> : null}
      {list.isPending ? <TableSkeleton /> : null}

      {list.data ? (
        <>
          <DataTable<ChampionshipRow>
            rows={rows}
            getKey={(row) => row.id}
            filtered={state.hasFilters}
            onClear={state.clearFilters}
            empty="Todavía no hay campeonatos."
            emptyHint="Crea el primer campeonato de la temporada y añádele competiciones."
            emptyAction={
              <Button size="sm" onClick={() => setCreating(true)}>
                Nuevo campeonato
              </Button>
            }
            columns={[
              {
                header: "Campeonato",
                cell: (row) => (
                  <div className="flex items-center gap-3">
                    <span className="border-border bg-muted/40 grid size-8 shrink-0 place-items-center border">
                      <HugeiconsIcon
                        icon={TrophyIcon}
                        strokeWidth={2}
                        className="text-brand size-4"
                      />
                    </span>
                    <div className="min-w-0">
                      <Link
                        to="/championships/$championshipId"
                        params={{ championshipId: row.id }}
                        className="block truncate font-semibold underline-offset-4 hover:underline"
                      >
                        {row.name}
                      </Link>
                      <span className="text-muted-foreground font-mono text-[10px] tracking-[0.04em]">
                        {row.seasonId
                          ? (seasonNames.get(row.seasonId) ?? row.seasonId)
                          : "Sin temporada"}
                      </span>
                    </div>
                  </div>
                ),
              },
              {
                header: "Competiciones",
                cell: (row) => (
                  <span className="font-mono text-xs tabular-nums">
                    {String(row.competitions_count ?? 0).padStart(2, "0")}
                  </span>
                ),
                className: "w-32 text-right",
              },
              {
                header: "Actualizado",
                cell: (row) => (
                  <span className="text-muted-foreground font-mono text-[11px]">
                    {formatDate(row.updated_at)}
                  </span>
                ),
                className: "hidden w-32 md:table-cell",
              },
              {
                header: "Estado",
                cell: (row) =>
                  (row.competitions_count ?? 0) > 0 ? (
                    <span className="border-success/35 bg-success/10 text-success inline-flex border px-1.5 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase">
                      con comps.
                    </span>
                  ) : (
                    <span className="border-destructive/35 bg-destructive/10 text-destructive inline-flex border px-1.5 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase">
                      vacío
                    </span>
                  ),
                className: "w-32",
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

      <ChampionshipSheet open={creating} onOpenChange={setCreating} seasons={seasonOptions} />
    </div>
  );
}
