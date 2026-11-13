import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import {
  ArrowRight01Icon,
  Building03Icon,
  Shirt01Icon,
  TrophyIcon,
  UserGroupIcon,
} from "@hugeicons/core-free-icons";
import { useState } from "react";

import { ErrorNotice, PageHeader, surfaceClass } from "@/components/app/page";
import { InitialsTag } from "@/components/app/initials-tag";
import { Badge } from "@/components/shadcn/badge";
import { Button } from "@/components/shadcn/button";
import { Skeleton } from "@/components/shadcn/skeleton";
import { athletes } from "@/features/athletes/api";
import { athleteKeys } from "@/features/athletes/queries";
import { AthleteSheet } from "@/features/athletes/components/athlete-sheet";
import { institutions, teams } from "@/features/organization/api";
import { organizationKeys } from "@/features/organization/queries";
import { championships, seasons, type ChampionshipAttributes } from "@/features/seasons/api";
import { ChampionshipSheet } from "@/features/seasons/components/championship-sheet";
import { seasonKeys } from "@/features/seasons/queries";
import { useHealth } from "@/features/settings/queries";
import { totalOf } from "@/lib/api/list";
import { relationshipId } from "@/lib/api/jsonapi";
import { displayName, formatDate, todayISO } from "@/lib/format";

type ChampionshipRow = ChampionshipAttributes & { id: string; seasonId?: string };

const countQuery = { page: 1, size: 10 } as const;

function Count({ value, loading }: { value?: number; loading?: boolean }) {
  if (loading) return <Skeleton className="h-9 w-14" />;
  return <>{String(value ?? 0).padStart(2, "0")}</>;
}

function PanelHead({
  children,
  count,
  action,
}: {
  children: React.ReactNode;
  count?: React.ReactNode;
  action?: React.ReactNode;
}) {
  return (
    <div className="flex items-center gap-3 border-b px-4 py-2.5">
      <span className="text-muted-foreground text-[10px] font-semibold tracking-[0.1em] uppercase">
        {children}
      </span>
      {count !== undefined ? (
        <span className="text-muted-foreground ml-auto font-mono text-[10px]">{count}</span>
      ) : null}
      {action}
    </div>
  );
}

// react-doctor-disable-next-line react-doctor/no-high-complexity-react-function
// react-doctor-disable-next-line react-doctor/no-giant-component
export function OverviewPage() {
  const [creatingChampionship, setCreatingChampionship] = useState(false);
  const [creatingAthlete, setCreatingAthlete] = useState(false);

  const seasonList = useQuery({
    queryKey: seasonKeys.allSeasons,
    queryFn: seasons.all,
  });
  const championshipList = useQuery({
    queryKey: seasonKeys.allChampionships,
    queryFn: championships.allGlobal,
  });
  const teamList = useQuery({
    queryKey: organizationKeys.allTeamsGlobal,
    queryFn: teams.allGlobal,
  });
  const athleteCount = useQuery({
    queryKey: athleteKeys.athleteList(countQuery),
    queryFn: () => athletes.list(countQuery),
  });
  const unaffiliated = useQuery({
    queryKey: athleteKeys.athleteList({ ...countQuery, filter: { affiliation: "none" } }),
    queryFn: () => athletes.list({ ...countQuery, filter: { affiliation: "none" } }),
  });
  const institutionCount = useQuery({
    queryKey: organizationKeys.institutionList(countQuery),
    queryFn: () => institutions.list(countQuery),
  });
  const recentAthletes = useQuery({
    queryKey: athleteKeys.athleteList({ page: 1, size: 10, sort: "-created_at" }),
    queryFn: () => athletes.list({ page: 1, size: 10, sort: "-created_at" }),
  });
  const health = useHealth();

  const sortedSeasons = [...(seasonList.data?.data ?? [])].sort((a, b) =>
    (b.attributes.start_date || b.attributes.created_at).localeCompare(
      a.attributes.start_date || a.attributes.created_at,
    ),
  );
  const today = todayISO();
  const activeSeason =
    sortedSeasons.find(
      (season) =>
        season.attributes.start_date &&
        season.attributes.end_date &&
        season.attributes.start_date <= today &&
        season.attributes.end_date >= today,
    ) ?? sortedSeasons[0];
  const seasonNames = new Map(
    (seasonList.data?.data ?? []).map((season) => [season.id, season.attributes.name]),
  );
  const seasonIsOpen = Boolean(
    activeSeason &&
    activeSeason.attributes.start_date &&
    activeSeason.attributes.end_date &&
    activeSeason.attributes.start_date <= today &&
    activeSeason.attributes.end_date >= today,
  );

  const championshipRows: ChampionshipRow[] =
    championshipList.data?.data.map((item) => ({
      ...item.attributes,
      id: item.id,
      seasonId: relationshipId(item.relationships, "season"),
    })) ?? [];
  const seasonChampionships = activeSeason
    ? championshipRows.filter((row) => row.seasonId === activeSeason.id)
    : championshipRows;
  const visibleChampionships = activeSeason ? seasonChampionships : championshipRows;
  const shownChampionships = visibleChampionships.slice(0, 5);

  const teamRows = teamList.data?.data ?? [];
  const teamsWithoutRoster = teamRows.filter(
    (team) => team.attributes.active && (team.attributes.athletes_count ?? 0) === 0,
  );
  const championshipsWithoutCompetitions = visibleChampionships.filter(
    (row) => (row.competitions_count ?? 0) === 0,
  );

  const rosterByInstitution = [
    ...teamRows.reduce((map, team) => {
      const name = team.attributes.institution_name || "Sin institución";
      map.set(name, (map.get(name) ?? 0) + (team.attributes.athletes_count ?? 0));
      return map;
    }, new Map<string, number>()),
  ]
    .sort((a, b) => b[1] - a[1])
    .slice(0, 5);
  const rosterMax = rosterByInstitution[0]?.[1] ?? 1;
  const totalPlayers = athleteCount.data ? totalOf(athleteCount.data) : undefined;

  const status = health.data?.data.attributes.status;

  return (
    <div className="space-y-5">
      <PageHeader
        title={activeSeason?.attributes.name ?? "Resumen"}
        meta="REGISTRO"
        description="La lista de salida de la federación: qué se compite, quién está en la plantilla y qué ficha necesita una decisión hoy."
        actions={
          <>
            <Button variant="outline" onClick={() => setCreatingAthlete(true)}>
              <HugeiconsIcon icon={UserGroupIcon} strokeWidth={2} />
              Registrar jugador
            </Button>
            <Button onClick={() => setCreatingChampionship(true)}>
              <HugeiconsIcon icon={TrophyIcon} strokeWidth={2} />
              Nuevo campeonato
            </Button>
          </>
        }
      />

      <div className="scoreboard grid grid-cols-2 overflow-hidden rounded-t-[2px] md:grid-cols-4">
        <div className="border-b border-white/15 p-4 md:border-r md:border-b-0">
          <div className="text-bar-foreground/60 flex items-center gap-1.5">
            <HugeiconsIcon icon={TrophyIcon} strokeWidth={2} className="size-3.5" />
            <span className="text-[10px] font-semibold tracking-[0.1em] uppercase">
              Campeonatos
            </span>
          </div>
          <div className="mt-1 font-display text-4xl font-semibold leading-none">
            <Count value={visibleChampionships.length} loading={championshipList.isPending} />
          </div>
          <div className="text-bar-foreground/55 mt-1 text-[10px]">
            {championshipsWithoutCompetitions.length} sin competiciones
          </div>
        </div>
        <div className="border-b border-white/15 p-4 md:border-r md:border-b-0">
          <div className="text-bar-foreground/60 flex items-center gap-1.5">
            <HugeiconsIcon icon={Shirt01Icon} strokeWidth={2} className="size-3.5" />
            <span className="text-[10px] font-semibold tracking-[0.1em] uppercase">Equipos</span>
          </div>
          <div className="mt-1 font-display text-4xl font-semibold leading-none">
            <Count
              value={teamList.data ? totalOf(teamList.data) : undefined}
              loading={teamList.isPending}
            />
          </div>
          <div className="text-bar-foreground/55 mt-1 text-[10px]">
            {teamsWithoutRoster.length} sin plantilla
          </div>
        </div>
        <div className="border-b border-white/15 p-4 md:border-r md:border-b-0">
          <div className="text-bar-foreground/60 flex items-center gap-1.5">
            <HugeiconsIcon icon={UserGroupIcon} strokeWidth={2} className="size-3.5" />
            <span className="text-[10px] font-semibold tracking-[0.1em] uppercase">Jugadores</span>
          </div>
          <div className="text-lane mt-1 font-display text-4xl font-semibold leading-none">
            <Count value={totalPlayers} loading={athleteCount.isPending} />
          </div>
          <div className="text-bar-foreground/55 mt-1 text-[10px]">
            {unaffiliated.data ? `${totalOf(unaffiliated.data) ?? 0} sin afiliación` : "—"}
          </div>
        </div>
        <div className="p-4">
          <div className="text-bar-foreground/60 flex items-center gap-1.5">
            <HugeiconsIcon icon={Building03Icon} strokeWidth={2} className="size-3.5" />
            <span className="text-[10px] font-semibold tracking-[0.1em] uppercase">
              Instituciones
            </span>
          </div>
          <div className="mt-1 font-display text-4xl font-semibold leading-none">
            <Count
              value={institutionCount.data ? totalOf(institutionCount.data) : undefined}
              loading={institutionCount.isPending}
            />
          </div>
          <div className="text-bar-foreground/55 mt-1 text-[10px]">clubes y ligas afiliadas</div>
        </div>
      </div>

      <div className="grid items-start gap-5 lg:grid-cols-[minmax(0,1.65fr)_minmax(280px,1fr)]">
        <div className="space-y-5">
          <div className={surfaceClass}>
            <PanelHead
              count={`${String(shownChampionships.length).padStart(2, "0")}`}
              action={
                <Link
                  to="/championships"
                  className="text-foreground ml-2 inline-flex items-center gap-1 text-[11px] font-semibold underline-offset-4 hover:underline"
                >
                  Ver todos
                  <HugeiconsIcon icon={ArrowRight01Icon} strokeWidth={2} className="size-3.5" />
                </Link>
              }
            >
              Lista de salida · campeonatos
            </PanelHead>
            {championshipList.error ? (
              <div className="p-4">
                <ErrorNotice
                  error={championshipList.error}
                  onRetry={() => championshipList.refetch()}
                />
              </div>
            ) : null}
            {championshipList.isPending ? (
              <div className="divide-y">
                {Array.from({ length: 4 }, (_, index) => (
                  <div key={index} className="px-4 py-3">
                    <Skeleton className="h-5 w-64 max-w-full" />
                  </div>
                ))}
              </div>
            ) : null}
            {!championshipList.isPending && shownChampionships.length === 0 ? (
              <div className="grid gap-2 p-6 text-center">
                <p className="page-title text-2xl">Todavía no hay campeonatos.</p>
                <p className="text-muted-foreground text-xs">
                  Crea el primero de la temporada y añádele competiciones.
                </p>
                <Button
                  size="sm"
                  className="justify-self-center"
                  onClick={() => setCreatingChampionship(true)}
                >
                  Nuevo campeonato
                </Button>
              </div>
            ) : null}
            {shownChampionships.map((row) => (
              <Link
                key={row.id}
                to="/championships/$championshipId"
                params={{ championshipId: row.id }}
                className="group hover:bg-muted/40 flex items-center gap-3 border-b px-4 py-3 last:border-b-0"
              >
                <span className="border-border bg-muted/40 grid size-8 shrink-0 place-items-center border">
                  <HugeiconsIcon icon={TrophyIcon} strokeWidth={2} className="text-brand size-4" />
                </span>
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-[13px] font-semibold">{row.name}</span>
                  <span className="text-muted-foreground block text-[10.5px]">
                    {row.seasonId
                      ? (seasonNames.get(row.seasonId) ?? "Sin temporada")
                      : "Sin temporada"}{" "}
                    · {row.competitions_count ?? 0} competiciones
                  </span>
                </span>
                <span className="hidden font-mono text-xs tabular-nums sm:block">
                  {String(row.competitions_count ?? 0).padStart(2, "0")}
                </span>
                {(row.competitions_count ?? 0) > 0 ? (
                  <Badge
                    variant="outline"
                    className="border-success/35 bg-success/10 text-success rounded-[1px] font-mono text-[9px] font-medium tracking-[0.06em] uppercase"
                  >
                    con comps.
                  </Badge>
                ) : (
                  <Badge
                    variant="outline"
                    className="border-destructive/35 bg-destructive/10 text-destructive rounded-[1px] font-mono text-[9px] font-medium tracking-[0.06em] uppercase"
                  >
                    vacío
                  </Badge>
                )}
                <HugeiconsIcon
                  icon={ArrowRight01Icon}
                  strokeWidth={2}
                  className="text-muted-foreground size-4 group-hover:text-foreground"
                />
              </Link>
            ))}
          </div>

          <div className={surfaceClass}>
            <PanelHead count="HOY">Últimos ingresos</PanelHead>
            {recentAthletes.isPending ? (
              <div className="divide-y">
                {Array.from({ length: 4 }, (_, index) => (
                  <div key={index} className="flex items-center gap-3 px-4 py-3">
                    <Skeleton className="size-8" />
                    <Skeleton className="h-4 w-48" />
                  </div>
                ))}
              </div>
            ) : null}
            {(recentAthletes.data?.data ?? []).slice(0, 5).map((item) => (
              <Link
                key={item.id}
                to="/athletes/$athleteId"
                params={{ athleteId: item.id }}
                className="hover:bg-muted/40 flex items-center gap-3 border-b px-4 py-2.5 last:border-b-0"
              >
                <InitialsTag name={item.attributes.name} />
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-[12.5px] font-semibold">
                    {displayName(
                      item.attributes.name,
                      item.attributes.first_name,
                      item.attributes.last_name,
                    )}
                  </span>
                  <span className="text-muted-foreground block text-[10.5px]">
                    {item.attributes.institution_name || "Sin institución"}
                    {item.attributes.team_name ? ` · ${item.attributes.team_name}` : ""}
                  </span>
                </span>
                <span className="text-muted-foreground font-mono text-[9px]">
                  {formatDate(item.attributes.created_at)}
                </span>
              </Link>
            ))}
          </div>
        </div>

        <div className="space-y-5">
          <div className="bg-field text-field-foreground overflow-hidden rounded-[2px] border border-field">
            <div className="flex items-center gap-2 border-b border-white/15 px-4 py-2.5">
              <span className="text-[10px] font-semibold tracking-[0.1em] text-white/55 uppercase">
                Pizarra · atención
              </span>
              <span className="text-lane ml-auto font-display text-sm font-semibold">
                {String(
                  championshipsWithoutCompetitions.length +
                    teamsWithoutRoster.length +
                    (unaffiliated.data ? (totalOf(unaffiliated.data) ?? 0) : 0),
                ).padStart(2, "0")}
              </span>
            </div>
            <Link
              to="/championships"
              search={{ status: "false", ...(activeSeason ? { season: activeSeason.id } : {}) }}
              className="grid grid-cols-[32px_1fr_14px] items-center gap-2.5 border-b border-dashed border-white/20 px-4 py-2.5 transition-colors hover:bg-white/5"
            >
              <span className="text-lane font-display text-2xl font-semibold leading-none">
                {String(championshipsWithoutCompetitions.length).padStart(2, "0")}
              </span>
              <span>
                <span className="block text-[12px] font-semibold text-white/90">
                  Campeonatos sin competiciones
                </span>
                <span className="block text-[10.5px] text-white/55">
                  Preparados pero sin reglamento fijado
                </span>
              </span>
              <HugeiconsIcon
                icon={ArrowRight01Icon}
                strokeWidth={2}
                className="size-3.5 text-white/50"
              />
            </Link>
            <Link
              to="/teams"
              search={{ roster: "false", status: "true" }}
              className="grid grid-cols-[32px_1fr_14px] items-center gap-2.5 border-b border-dashed border-white/20 px-4 py-2.5 transition-colors hover:bg-white/5"
            >
              <span className="text-lane font-display text-2xl font-semibold leading-none">
                {String(teamsWithoutRoster.length).padStart(2, "0")}
              </span>
              <span>
                <span className="block text-[12px] font-semibold text-white/90">
                  Equipos sin plantilla
                </span>
                <span className="block text-[10.5px] text-white/55">Revisar antes de competir</span>
              </span>
              <HugeiconsIcon
                icon={ArrowRight01Icon}
                strokeWidth={2}
                className="size-3.5 text-white/50"
              />
            </Link>
            <Link
              to="/athletes"
              search={{ affiliation: "none" }}
              className="grid grid-cols-[32px_1fr_14px] items-center gap-2.5 px-4 py-2.5 transition-colors hover:bg-white/5"
            >
              <span className="text-lane font-display text-2xl font-semibold leading-none">
                {unaffiliated.data ? String(totalOf(unaffiliated.data) ?? 0).padStart(2, "0") : "—"}
              </span>
              <span>
                <span className="block text-[12px] font-semibold text-white/90">
                  Jugadores sin afiliación
                </span>
                <span className="block text-[10.5px] text-white/55">Sin institución activa</span>
              </span>
              <HugeiconsIcon
                icon={ArrowRight01Icon}
                strokeWidth={2}
                className="size-3.5 text-white/50"
              />
            </Link>
            <div className="flex items-center gap-2 border-t border-white/15 px-4 py-2.5 text-[11px] text-white/55">
              <span className="bg-lane size-1.5 rounded-full" />
              {health.isPending
                ? "Comprobando la API"
                : health.isError
                  ? "API sin respuesta"
                  : `API ${status === "ok" ? "disponible" : (status ?? "disponible")}`}
              <span className="ml-auto font-mono text-[9px] text-white/35">health</span>
            </div>
          </div>

          <div className={surfaceClass}>
            <PanelHead count="TOP 5">Plantillas por institución</PanelHead>
            <div className="grid gap-3 p-4">
              {rosterByInstitution.length === 0 ? (
                <p className="text-muted-foreground text-[11.5px]">Sin equipos todavía.</p>
              ) : null}
              {rosterByInstitution.map(([name, count]) => (
                <div key={name} className="grid gap-1">
                  <div className="flex items-baseline justify-between gap-3 text-[11.5px]">
                    <span className="truncate">{name}</span>
                    <span className="text-muted-foreground font-mono text-[10.5px]">{count}</span>
                  </div>
                  <div className="bg-muted/60 border-border h-2 border">
                    <div
                      className="bg-brand h-full"
                      style={{ width: `${Math.max(4, Math.round((count / rosterMax) * 100))}%` }}
                    />
                  </div>
                </div>
              ))}
            </div>
          </div>

          <div className={surfaceClass}>
            <PanelHead>Ficha de temporada</PanelHead>
            <dl>
              <div className="grid grid-cols-[110px_1fr] gap-2 border-b px-4 py-2 text-xs">
                <dt className="text-muted-foreground">Referencia de edad</dt>
                <dd className="font-mono text-[11px]">
                  {activeSeason?.attributes.age_reference_date ?? "—"}
                </dd>
              </div>
              <div className="grid grid-cols-[110px_1fr] gap-2 border-b px-4 py-2 text-xs">
                <dt className="text-muted-foreground">Juvenil hasta</dt>
                <dd>{activeSeason?.attributes.juvenile_max_age ?? "Sin definir"}</dd>
              </div>
              <div className="grid grid-cols-[110px_1fr] gap-2 border-b px-4 py-2 text-xs">
                <dt className="text-muted-foreground">Periodo</dt>
                <dd className="font-mono text-[11px]">
                  {activeSeason
                    ? `${activeSeason.attributes.start_date || "—"} → ${activeSeason.attributes.end_date || "—"}`
                    : "—"}
                </dd>
              </div>
              <div className="grid grid-cols-[110px_1fr] gap-2 px-4 py-2 text-xs">
                <dt className="text-muted-foreground">Estado</dt>
                <dd>
                  <span
                    className={
                      seasonIsOpen
                        ? "border-success/35 bg-success/10 text-success inline-flex border px-1.5 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase"
                        : "border-border bg-muted/30 text-muted-foreground inline-flex border px-1.5 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase"
                    }
                  >
                    {seasonIsOpen ? "abierta" : "cerrada"}
                  </span>
                </dd>
              </div>
            </dl>
          </div>
        </div>
      </div>

      <footer className="text-muted-foreground flex flex-wrap justify-between gap-3 border-t pt-3 text-[10px]">
        <span>Los datos salen del registro de la federación, no de una copia local.</span>
        <span className="font-mono">DORSAL / REGISTRO</span>
      </footer>

      <ChampionshipSheet
        open={creatingChampionship}
        onOpenChange={setCreatingChampionship}
        seasons={sortedSeasons.map((season) => ({ id: season.id, name: season.attributes.name }))}
      />
      <AthleteSheet open={creatingAthlete} onOpenChange={setCreatingAthlete} />
    </div>
  );
}
