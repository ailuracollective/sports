import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { PlusSignIcon } from "@hugeicons/core-free-icons";
import { HugeiconsIcon } from "@hugeicons/react";
import { useState } from "react";

import { DataTable } from "@/components/app/data-table";
import { ListToolbar, Pagination, useListSearch } from "@/components/app/list-controls";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { lastPage, totalOf } from "@/lib/api/list";
import { formatCalendarDate } from "@/lib/format";
import { seasons, type SeasonAttributes } from "../api";
import { SeasonSheet } from "../components/season-sheet";
import { seasonKeys } from "../queries";

export function SeasonsPage() {
  const [creating, setCreating] = useState(false);
  const state = useListSearch({ sort: "name" });
  const list = useQuery({
    queryKey: seasonKeys.list(state.query),
    queryFn: () => seasons.list(state.query),
    placeholderData: keepPreviousData,
  });

  return (
    <div className="space-y-5">
      <PageHeader
        title="Temporadas"
        meta={
          list.data ? `${String(totalOf(list.data) ?? 0).padStart(2, "0")} · REGISTRO` : "REGISTRO"
        }
        description="Cada temporada agrupa campeonatos y competiciones, fija la fecha de referencia de edad y define hasta qué edad un jugador es juvenil."
        actions={
          <Button onClick={() => setCreating(true)}>
            <HugeiconsIcon icon={PlusSignIcon} strokeWidth={2} />
            Nueva temporada
          </Button>
        }
      />

      <ListToolbar
        state={state}
        busy={list.isFetching}
        filters={[{ field: "name", label: "Buscar", placeholder: "Nombre de la temporada" }]}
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
            emptyHint="Una temporada define la fecha de referencia de edad, el periodo y el umbral juvenil."
            emptyAction={
              <Button size="sm" onClick={() => setCreating(true)}>
                Nueva temporada
              </Button>
            }
            columns={[
              {
                header: "Temporada",
                cell: (row) => (
                  <Link
                    to="/seasons/$seasonId"
                    params={{ seasonId: row.id }}
                    className="inline-block max-w-md font-semibold underline-offset-4 hover:underline"
                  >
                    {row.name}
                  </Link>
                ),
              },
              {
                header: "Referencia de edad",
                cell: (row) => (
                  <span className="font-mono text-[11px]">
                    {formatCalendarDate(row.age_reference_date)}
                  </span>
                ),
                className: "hidden w-40 sm:table-cell",
              },
              {
                header: "Periodo",
                cell: (row) =>
                  row.start_date || row.end_date ? (
                    <span className="font-mono text-[11px]">
                      {formatCalendarDate(row.start_date || "—")} →{" "}
                      {formatCalendarDate(row.end_date || "—")}
                    </span>
                  ) : (
                    "—"
                  ),
                className: "hidden w-56 md:table-cell",
              },
              {
                header: "Juvenil hasta",
                cell: (row) =>
                  row.juvenile_max_age ? (
                    <span className="text-xs">{row.juvenile_max_age} años</span>
                  ) : (
                    <span className="border-border text-muted-foreground inline-flex border px-1.5 py-0.5 font-mono text-[9px] tracking-[0.06em] uppercase">
                      sin definir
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

      <SeasonSheet open={creating} onOpenChange={setCreating} />
    </div>
  );
}
