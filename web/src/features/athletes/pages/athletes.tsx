import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import { PlusSignIcon } from "@hugeicons/core-free-icons";
import { useState } from "react";

import { DataTable } from "@/components/app/data-table";
import { RecordImage } from "@/components/app/record-image";
import { ListToolbar, Pagination, useListSearch } from "@/components/app/list-controls";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { lastPage, totalOf } from "@/lib/api/list";
import { mediaOf } from "@/lib/api/media";
import { relationshipId } from "@/lib/api/jsonapi";
import { ageAt, displayName, formatCalendarDate } from "@/lib/format";
import { useActiveSeason } from "@/features/seasons/queries";
import { institutions, teams } from "@/features/organization/api";
import { organizationKeys } from "@/features/organization/queries";
import { athletes, type AthleteSummaryAttributes } from "../api";
import { AthleteSheet } from "../components/athlete-sheet";
import { athleteKeys } from "../queries";

type AthleteRow = AthleteSummaryAttributes & {
  id: string;
  age?: number;
  juvenile?: boolean;
};

function initials(name: string) {
  const parts = name.trim().split(/\s+/).slice(0, 2);
  return parts.map((part) => part[0]?.toUpperCase() ?? "").join("") || "?";
}

export function AthletesPage() {
  const [creating, setCreating] = useState(false);
  const state = useListSearch({
    sort: "name",
    searchField: "search",
    filterFields: {
      institution: "institution_id",
      team: "team_id",
      affiliation: "affiliation",
    },
  });

  const list = useQuery({
    queryKey: athleteKeys.athleteList(state.query),
    queryFn: () => athletes.list(state.query),
    placeholderData: keepPreviousData,
  });
  const institutionList = useQuery({
    queryKey: organizationKeys.allInstitutions,
    queryFn: institutions.all,
  });
  const teamList = useQuery({
    queryKey: organizationKeys.allTeamsList({ page: 1, size: 100, sort: "name" }),
    queryFn: () => teams.listAll({ page: 1, size: 100, sort: "name" }),
  });
  const activeSeason = useActiveSeason();
  const season = activeSeason.active;

  const institutionsOptions =
    institutionList.data?.data.map((item) => ({ id: item.id, name: item.attributes.name })) ?? [];
  const selectedInstitution = state.query.filter?.["institution_id"];
  const teamsOptions =
    teamList.data?.data
      .map((item) => ({
        id: item.id,
        name: item.attributes.name,
        institutionId: relationshipId(item.relationships, "institution") ?? "",
        institution: item.attributes.institution_name ?? "",
      }))
      .filter((item) => !selectedInstitution || item.institutionId === selectedInstitution) ?? [];

  const rows: AthleteRow[] =
    list.data?.data.map((item) => {
      const age =
        season && item.attributes.birth_date
          ? ageAt(item.attributes.birth_date, season.attributes.age_reference_date)
          : undefined;
      const juvenile =
        age !== undefined && season?.attributes.juvenile_max_age != null
          ? age <= season.attributes.juvenile_max_age
          : undefined;
      return { ...item.attributes, id: item.id, age, juvenile };
    }) ?? [];

  return (
    <div className="space-y-5">
      <PageHeader
        title="Jugadores"
        meta={
          list.data
            ? `${String(totalOf(list.data) ?? rows.length).padStart(2, "0")} · REGISTRO`
            : "REGISTRO"
        }
        description="La identidad estable de cada jugador, su institución actual y el historial que la sostiene. La cédula es única."
        actions={
          <Button onClick={() => setCreating(true)}>
            <HugeiconsIcon icon={PlusSignIcon} strokeWidth={2} />
            Registrar jugador
          </Button>
        }
      />

      <ListToolbar
        state={state}
        busy={list.isFetching}
        filters={[{ field: "search", label: "Buscar", placeholder: "Nombre o cédula" }]}
        selects={[
          {
            label: "Institución",
            value: (state.query.filter?.["institution_id"] as string | undefined) ?? "",
            placeholder: "Todas las instituciones",
            options: [
              { value: "", label: "Todas las instituciones" },
              ...institutionsOptions.map((institution) => ({
                value: institution.id,
                label: institution.name,
              })),
            ],
            onChange: (value) => {
              state.setParam("institution", value || undefined);
              state.setParam("team", undefined);
            },
          },
          {
            label: "Equipo",
            value: (state.query.filter?.["team_id"] as string | undefined) ?? "",
            placeholder: "Todos los equipos",
            options: [
              { value: "", label: "Todos los equipos" },
              ...teamsOptions.map((team) => ({
                value: team.id,
                label: selectedInstitution ? team.name : `${team.name} · ${team.institution}`,
              })),
            ],
            onChange: (value) => state.setParam("team", value || undefined),
          },
          {
            label: "Afiliación",
            value: (state.query.filter?.["affiliation"] as string | undefined) ?? "",
            placeholder: "Todas las afiliaciones",
            options: [
              { value: "", label: "Todas las afiliaciones" },
              { value: "active", label: "Con afiliación activa" },
              { value: "none", label: "Sin afiliación" },
            ],
            onChange: (value) => state.setParam("affiliation", value || undefined),
          },
        ]}
        sortOptions={[
          { value: "name", label: "Nombre" },
          { value: "document_number", label: "Cédula" },
          { value: "birth_date", label: "Nacimiento" },
          { value: "-created_at", label: "Más recientes" },
        ]}
      />

      {list.error ? <ErrorNotice error={list.error} onRetry={() => list.refetch()} /> : null}
      {list.isPending ? <TableSkeleton /> : null}

      {list.data ? (
        <>
          <DataTable<AthleteRow>
            rows={rows}
            getKey={(row) => row.id}
            filtered={state.hasFilters}
            onClear={state.clearFilters}
            empty="Todavía no hay jugadores."
            emptyHint="Registra la identidad de un jugador y después afílialo a una institución."
            emptyAction={
              <Button size="sm" onClick={() => setCreating(true)}>
                Registrar jugador
              </Button>
            }
            columns={[
              {
                header: "Jugador",
                cell: (row) => (
                  <div className="flex items-center gap-3">
                    <RecordImage
                      src={mediaOf(row.media, "photo")?.url}
                      alt={displayName(row.name, row.first_name, row.last_name)}
                      size={32}
                      aspect="portrait"
                      fallback={
                        <span className="font-mono text-[10px] font-semibold">
                          {initials(displayName(row.name, row.first_name, row.last_name))}
                        </span>
                      }
                    />
                    <div className="min-w-0">
                      <Link
                        to="/athletes/$athleteId"
                        params={{ athleteId: row.id }}
                        className="block truncate font-semibold underline-offset-4 hover:underline"
                      >
                        {displayName(row.name, row.first_name, row.last_name)}
                      </Link>
                      <span className="text-muted-foreground font-mono text-[10px]">
                        {row.foreigner ? "Documento extranjero" : "Cédula nacional"}
                      </span>
                    </div>
                  </div>
                ),
              },
              {
                header: "Cédula",
                cell: (row) => <span className="font-mono text-[11px]">{row.document_number}</span>,
                className: "hidden w-32 sm:table-cell",
              },
              {
                header: "Nacimiento",
                cell: (row) => (
                  <span className="font-mono text-[11px] text-muted-foreground">
                    {formatCalendarDate(row.birth_date)}
                    {row.age !== undefined ? ` · ${row.age} años` : ""}
                  </span>
                ),
                className: "hidden w-32 lg:table-cell",
              },
              {
                header: "Institución actual",
                cell: (row) => (
                  <span className="text-xs">{row.institution_name || "Sin institución"}</span>
                ),
                className: "hidden w-48 md:table-cell",
              },
              {
                header: "Equipo",
                cell: (row) => <span className="text-xs">{row.team_name || "—"}</span>,
                className: "hidden w-28 xl:table-cell",
              },
              {
                header: "Categoría",
                cell: (row) =>
                  row.juvenile === true ? (
                    <span className="border-success/35 bg-success/10 text-success inline-flex border px-1.5 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase">
                      juvenil
                    </span>
                  ) : row.juvenile === false ? (
                    <span className="border-border bg-muted/30 text-muted-foreground inline-flex border px-1.5 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase">
                      no juvenil
                    </span>
                  ) : (
                    <span className="text-muted-foreground font-mono text-[9px] tracking-[0.06em] uppercase">
                      sin definir
                    </span>
                  ),
                className: "hidden w-28 lg:table-cell",
              },
              {
                header: "Afiliación",
                cell: (row) =>
                  row.institution_name ? (
                    <span className="border-success/35 bg-success/10 text-success inline-flex border px-1.5 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase">
                      activa
                    </span>
                  ) : (
                    <span className="border-destructive/35 bg-destructive/10 text-destructive inline-flex border px-1.5 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase">
                      sin afiliación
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

      <AthleteSheet open={creating} onOpenChange={setCreating} />
    </div>
  );
}
