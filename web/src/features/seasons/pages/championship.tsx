import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Link, useParams } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import { PlusSignIcon, PuzzleIcon } from "@hugeicons/core-free-icons";
import { useState } from "react";

import { DataTable } from "@/components/app/data-table";
import { ListToolbar, Pagination, useListSearch } from "@/components/app/list-controls";
import {
  BackLink,
  ErrorNotice,
  PageHeader,
  PageSkeleton,
  TableSkeleton,
} from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { lastPage, totalOf } from "@/lib/api/list";
import { relationshipId } from "@/lib/api/jsonapi";
import { formatDate, formatState } from "@/lib/format";
import { championships, competitions, seasons, type CompetitionAttributes } from "../api";
import { ChampionshipEditSheet } from "../components/championship-edit-sheet";
import { CompetitionSheet } from "../components/competition-sheet";
import { seasonKeys } from "../queries";

type CompetitionRow = CompetitionAttributes & { id: string };

export function ChampionshipPage() {
  const { championshipId } = useParams({ from: "/_app/championships/$championshipId" });
  const [editing, setEditing] = useState(false);
  const [creating, setCreating] = useState(false);
  const state = useListSearch({ sort: "name" });

  const championship = useQuery({
    queryKey: seasonKeys.championship(championshipId),
    queryFn: () => championships.get(championshipId),
  });
  const seasonId = relationshipId(championship.data?.data.relationships, "season");
  const season = useQuery({
    queryKey: seasonKeys.detail(seasonId ?? ""),
    queryFn: () => seasons.get(seasonId ?? ""),
    enabled: Boolean(seasonId),
  });
  const list = useQuery({
    queryKey: seasonKeys.competitionList(championshipId, state.query),
    queryFn: () => competitions.list(championshipId, state.query),
    placeholderData: keepPreviousData,
  });

  if (championship.isPending) return <PageSkeleton />;
  if (championship.error) {
    return <ErrorNotice error={championship.error} onRetry={() => championship.refetch()} />;
  }

  const attributes = championship.data.data.attributes;
  const rows: CompetitionRow[] =
    list.data?.data.map((item) => ({ ...item.attributes, id: item.id })) ?? [];
  const seasonAttributes = season.data?.data.attributes;
  const competitionCount = Math.max(attributes.competitions_count ?? 0, rows.length);

  return (
    <div className="space-y-5">
      <PageHeader
        back={<BackLink to="/championships">Campeonatos</BackLink>}
        title={attributes.name}
        meta={seasonAttributes?.name ?? "Sin temporada"}
        description="La ficha del torneo y sus competiciones. Cada competición fija una modalidad y una revisión publicada del reglamento."
        actions={
          <>
            <Button variant="outline" onClick={() => setEditing(true)}>
              Editar
            </Button>
            <Button onClick={() => setCreating(true)}>
              <HugeiconsIcon icon={PlusSignIcon} strokeWidth={2} />
              Nueva competición
            </Button>
          </>
        }
      />

      <div className="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_300px]">
        <div className="space-y-4">
          <div className="flex flex-wrap items-center gap-2">
            {competitionCount > 0 ? (
              <span className="border-success/35 bg-success/10 text-success inline-flex border px-2 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase">
                con competiciones
              </span>
            ) : (
              <span className="border-destructive/35 bg-destructive/10 text-destructive inline-flex border px-2 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase">
                sin competiciones
              </span>
            )}
            <span className="text-muted-foreground font-mono text-[10px] tracking-[0.04em]">
              {competitionCount} competiciones · creado {formatDate(attributes.created_at)}
            </span>
          </div>

          <ListToolbar
            state={state}
            busy={list.isFetching}
            filters={[{ field: "name", label: "Buscar", placeholder: "Nombre de la competición" }]}
            sortOptions={[
              { value: "name", label: "Nombre" },
              { value: "-created_at", label: "Más recientes" },
            ]}
          />

          {list.error ? <ErrorNotice error={list.error} onRetry={() => list.refetch()} /> : null}
          {list.isPending ? <TableSkeleton rows={3} /> : null}

          {list.data ? (
            <>
              <DataTable<CompetitionRow>
                rows={rows}
                getKey={(row) => row.id}
                filtered={state.hasFilters}
                onClear={state.clearFilters}
                empty="Este campeonato todavía no tiene competiciones."
                emptyHint="Añade la primera competición y fija la revisión publicada de su reglamento."
                emptyAction={
                  <Button size="sm" onClick={() => setCreating(true)}>
                    Nueva competición
                  </Button>
                }
                columns={[
                  {
                    header: "Competición",
                    cell: (row) => (
                      <div className="flex items-center gap-3">
                        <span className="border-border bg-muted/40 grid size-8 shrink-0 place-items-center border">
                          <HugeiconsIcon
                            icon={PuzzleIcon}
                            strokeWidth={2}
                            className="text-muted-foreground size-4"
                          />
                        </span>
                        <div className="min-w-0">
                          <div className="truncate font-semibold">{row.name}</div>
                          <div className="text-muted-foreground font-mono text-[10px]">
                            {row.modality_name ?? row.modality_id}
                          </div>
                        </div>
                      </div>
                    ),
                  },
                  {
                    header: "Reglamento",
                    cell: (row) =>
                      row.ruleset_code ? (
                        <div>
                          <div className="font-mono text-[11px]">
                            {row.ruleset_code} · v{row.ruleset_revision}
                          </div>
                          <div className="text-muted-foreground text-[10px]">
                            {formatState(row.ruleset_state ?? "")}
                          </div>
                        </div>
                      ) : (
                        <span className="text-muted-foreground font-mono text-[11px]">
                          {row.ruleset_version_id}
                        </span>
                      ),
                    className: "w-44",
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

        <aside className="space-y-4">
          <div className="panel">
            <div className="border-b p-3">
              <h2 className="text-muted-foreground text-[10px] font-semibold tracking-[0.1em] uppercase">
                Ficha del campeonato
              </h2>
            </div>
            <dl>
              <div className="grid grid-cols-[100px_1fr] gap-2 border-b px-3 py-2 text-xs">
                <dt className="text-muted-foreground">Temporada</dt>
                <dd>
                  {seasonAttributes ? (
                    <Link
                      to="/seasons/$seasonId"
                      params={{ seasonId: seasonId ?? "" }}
                      className="font-medium underline-offset-4 hover:underline"
                    >
                      {seasonAttributes.name}
                    </Link>
                  ) : (
                    "—"
                  )}
                </dd>
              </div>
              <div className="grid grid-cols-[100px_1fr] gap-2 border-b px-3 py-2 text-xs">
                <dt className="text-muted-foreground">Referencia</dt>
                <dd className="font-mono text-[11px]">
                  {seasonAttributes?.age_reference_date ?? "—"}
                </dd>
              </div>
              <div className="grid grid-cols-[100px_1fr] gap-2 border-b px-3 py-2 text-xs">
                <dt className="text-muted-foreground">Competiciones</dt>
                <dd className="font-mono text-[11px]">{competitionCount}</dd>
              </div>
              <div className="grid grid-cols-[100px_1fr] gap-2 px-3 py-2 text-xs">
                <dt className="text-muted-foreground">Creado</dt>
                <dd className="font-mono text-[11px]">{formatDate(attributes.created_at)}</dd>
              </div>
            </dl>
            <p className="border-t bg-muted/30 p-3 text-[11px] text-muted-foreground">
              Una competición conserva la revisión con la que se validó. Si el reglamento cambia
              después, el historial no se reinterpreta.
            </p>
          </div>

          <div className="panel">
            <div className="border-b p-3">
              <h2 className="text-muted-foreground text-[10px] font-semibold tracking-[0.1em] uppercase">
                Siguiente paso
              </h2>
            </div>
            <div className="grid gap-2 p-3">
              <p className="text-muted-foreground text-[11.5px]">
                {rows.length > 0
                  ? "Revisa que cada competición tenga su revisión publicada antes de cerrar la ficha."
                  : "Añade la primera competición para que este campeonato empiece a existir en el calendario."}
              </p>
              <Button variant="outline" size="sm" onClick={() => setCreating(true)}>
                Nueva competición
              </Button>
            </div>
          </div>
        </aside>
      </div>

      <ChampionshipEditSheet
        open={editing}
        onOpenChange={setEditing}
        championshipId={championshipId}
        initialName={attributes.name}
      />
      <CompetitionSheet
        open={creating}
        onOpenChange={setCreating}
        championshipId={championshipId}
      />
    </div>
  );
}
