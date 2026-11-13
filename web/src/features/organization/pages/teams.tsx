import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import { PlusSignIcon, Shirt01Icon } from "@hugeicons/core-free-icons";
import { useState } from "react";

import { DataTable } from "@/components/app/data-table";
import { RecordImage } from "@/components/app/record-image";
import { ListToolbar, Pagination, useListSearch } from "@/components/app/list-controls";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { lastPage, totalOf } from "@/lib/api/list";
import { mediaOf } from "@/lib/api/media";
import { formatDate } from "@/lib/format";
import { institutions, teams, type TeamAttributes } from "../api";
import { TeamSheet } from "../components/team-sheet";
import { organizationKeys } from "../queries";

type TeamRow = TeamAttributes & { id: string };

export function TeamsPage() {
  const [creating, setCreating] = useState(false);
  const state = useListSearch({
    sort: "name",
    filterFields: { institution: "institution_id", status: "active", roster: "has_roster" },
  });

  const list = useQuery({
    queryKey: organizationKeys.allTeamsList(state.query),
    queryFn: () => teams.listAll(state.query),
    placeholderData: keepPreviousData,
  });
  const institutionList = useQuery({
    queryKey: organizationKeys.allInstitutions,
    queryFn: institutions.all,
  });

  const institutionOptions =
    institutionList.data?.data.map((item) => ({ id: item.id, name: item.attributes.name })) ?? [];

  const rows: TeamRow[] =
    list.data?.data.map((item) => ({ ...item.attributes, id: item.id })) ?? [];

  return (
    <div className="space-y-5">
      <PageHeader
        title="Equipos"
        meta={
          list.data
            ? `${String(totalOf(list.data) ?? rows.length).padStart(2, "0")} · REGISTRO`
            : "REGISTRO"
        }
        description="Las plantillas de cada institución. Un equipo pertenece a una institución y reúne a los jugadores que compiten con ella."
        actions={
          <Button onClick={() => setCreating(true)}>
            <HugeiconsIcon icon={PlusSignIcon} strokeWidth={2} />
            Nuevo equipo
          </Button>
        }
      />

      <ListToolbar
        state={state}
        busy={list.isFetching}
        filters={[{ field: "name", label: "Buscar", placeholder: "Nombre del equipo" }]}
        selects={[
          {
            label: "Institución",
            value: (state.query.filter?.["institution_id"] as string | undefined) ?? "",
            placeholder: "Todas las instituciones",
            options: [
              { value: "", label: "Todas las instituciones" },
              ...institutionOptions.map((institution) => ({
                value: institution.id,
                label: institution.name,
              })),
            ],
            onChange: (value) => state.setParam("institution", value || undefined),
          },
          {
            label: "Estado",
            value: (state.query.filter?.["active"] as string | undefined) ?? "",
            placeholder: "Todos los estados",
            options: [
              { value: "", label: "Todos los estados" },
              { value: "true", label: "Activos" },
              { value: "false", label: "Inactivos" },
            ],
            onChange: (value) => state.setParam("status", value || undefined),
          },
          {
            label: "Plantilla",
            value: (state.query.filter?.["has_roster"] as string | undefined) ?? "",
            placeholder: "Todas las plantillas",
            options: [
              { value: "", label: "Todas las plantillas" },
              { value: "true", label: "Con plantilla" },
              { value: "false", label: "Sin plantilla" },
            ],
            onChange: (value) => state.setParam("roster", value || undefined),
          },
        ]}
        sortOptions={[
          { value: "name", label: "Nombre" },
          { value: "-created_at", label: "Más recientes" },
          { value: "-roster", label: "Plantilla" },
        ]}
      />

      {list.error ? <ErrorNotice error={list.error} onRetry={() => list.refetch()} /> : null}
      {list.isPending ? <TableSkeleton /> : null}

      {list.data ? (
        <>
          <DataTable<TeamRow>
            rows={rows}
            getKey={(row) => row.id}
            filtered={state.hasFilters}
            onClear={state.clearFilters}
            empty="Todavía no hay equipos."
            emptyHint="Crea el primer equipo de una institución y empieza a registrar su plantilla."
            emptyAction={
              <Button size="sm" onClick={() => setCreating(true)}>
                Nuevo equipo
              </Button>
            }
            columns={[
              {
                header: "Equipo",
                cell: (row) => (
                  <div className="flex items-center gap-3">
                    <RecordImage
                      src={mediaOf(row.media, "crest")?.url}
                      alt={row.name}
                      size={32}
                      fit="contain"
                      fallback={
                        <HugeiconsIcon
                          icon={Shirt01Icon}
                          strokeWidth={2}
                          className="text-brand size-4"
                        />
                      }
                    />
                    <div className="min-w-0">
                      <Link
                        to="/teams/$teamId"
                        params={{ teamId: row.id }}
                        className="block truncate font-semibold underline-offset-4 hover:underline"
                      >
                        {row.name}
                      </Link>
                      <span className="text-muted-foreground text-[10px]">
                        {row.description || "Sin descripción"}
                      </span>
                    </div>
                  </div>
                ),
              },
              {
                header: "Institución",
                cell: (row) => (
                  <span className="text-muted-foreground text-xs">
                    {row.institution_name ?? "—"}
                  </span>
                ),
                className: "hidden md:table-cell",
              },
              {
                header: "Plantilla",
                cell: (row) => (
                  <span className="font-mono text-xs tabular-nums">
                    {row.athletes_count === undefined
                      ? "—"
                      : String(row.athletes_count).padStart(2, "0")}
                  </span>
                ),
                className: "w-24 text-right",
              },
              {
                header: "Estado",
                cell: (row) => (
                  <span
                    className={
                      row.active
                        ? "border-success/35 bg-success/10 text-success inline-flex border px-1.5 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase"
                        : "border-border bg-muted/30 text-muted-foreground inline-flex border px-1.5 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase"
                    }
                  >
                    {row.active ? "activo" : "inactivo"}
                  </span>
                ),
                className: "w-24",
              },
              {
                header: "Actualizado",
                cell: (row) => (
                  <span className="text-muted-foreground font-mono text-[11px]">
                    {formatDate(row.updated_at)}
                  </span>
                ),
                className: "hidden w-32 lg:table-cell",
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

      <TeamSheet open={creating} onOpenChange={setCreating} institutions={institutionOptions} />
    </div>
  );
}
