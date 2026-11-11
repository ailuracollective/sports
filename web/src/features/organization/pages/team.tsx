import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useParams } from "@tanstack/react-router";
import { useState } from "react";

import { ConfirmDialog } from "@/components/app/confirm-dialog";
import { DataTable } from "@/components/app/data-table";
import { Hint } from "@/components/app/hint";
import { ListToolbar, Pagination, useListState } from "@/components/app/list-controls";
import {
  NamedResourceDialog,
  type NamedResourceInput,
} from "@/components/app/named-resource-dialog";
import {
  BackLink,
  ErrorNotice,
  PageHeader,
  PageSkeleton,
  TableSkeleton,
} from "@/components/app/page";
import { StatusBadge } from "@/components/app/status-badge";
import { Button } from "@/components/shadcn/button";
import { lastPage, totalOf } from "@/lib/api/list";
import { formatCalendarDate } from "@/lib/format";
import { athletes, type AthleteAttributes } from "@/features/athletes/api";
import {
  BatchAthleteDialog,
  type BatchAthleteDialogValues,
} from "@/features/athletes/components/batch-athlete-dialog";
import { athleteKeys } from "@/features/athletes/queries";
import { institutions, teams } from "../api";
import { relationshipId } from "../relationships";
import { organizationKeys } from "../queries";

export function TeamDetailPage() {
  const { teamId } = useParams({ from: "/_app/teams/$teamId" });
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [deactivating, setDeactivating] = useState(false);
  const [batching, setBatching] = useState(false);
  const [batchCreated, setBatchCreated] = useState(0);
  const rosterState = useListState({ sort: "name" });

  const team = useQuery({
    queryKey: organizationKeys.team(teamId),
    queryFn: () => teams.get(teamId),
  });
  const institutionId = relationshipId(team.data?.data.relationships, "institution");

  const institution = useQuery({
    queryKey: organizationKeys.institution(institutionId ?? ""),
    queryFn: () => institutions.get(institutionId ?? ""),
    enabled: Boolean(institutionId),
  });
  const roster = useQuery({
    queryKey: athleteKeys.teamRosterList(teamId, rosterState.query),
    queryFn: () => athletes.teamRoster(teamId, rosterState.query),
    placeholderData: keepPreviousData,
  });

  const update = useMutation({
    mutationFn: (values: NamedResourceInput) => teams.update(teamId, values),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: organizationKeys.team(teamId) });
      if (institutionId) {
        await queryClient.invalidateQueries({ queryKey: organizationKeys.teams(institutionId) });
      }
      setEditing(false);
    },
  });

  const deactivate = useMutation({
    mutationFn: () => teams.deactivate(teamId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: organizationKeys.team(teamId) });
      if (institutionId) {
        await queryClient.invalidateQueries({ queryKey: organizationKeys.teams(institutionId) });
      }
      setDeactivating(false);
    },
  });

  const batch = useMutation({
    mutationFn: (values: BatchAthleteDialogValues) =>
      athletes.batch({
        team_id: teamId,
        start_date: values.start_date,
        athletes: values.athletes,
      }),
    onSuccess: async (created) => {
      await queryClient.invalidateQueries({ queryKey: athleteKeys.athletes });
      await queryClient.invalidateQueries({ queryKey: athleteKeys.teamRoster(teamId) });
      setBatchCreated(created.data.length);
      setBatching(false);
    },
    onError: async () => {
      await queryClient.invalidateQueries({ queryKey: athleteKeys.athletes });
      await queryClient.invalidateQueries({ queryKey: athleteKeys.teamRoster(teamId) });
    },
  });

  if (team.isPending) return <PageSkeleton />;
  if (team.error) {
    return <ErrorNotice error={team.error} onRetry={() => team.refetch()} />;
  }

  const attributes = team.data.data.attributes;
  const institutionName = institution.data?.data.attributes.name;

  return (
    <div className="space-y-6">
      <PageHeader
        back={
          institutionId ? (
            <BackLink to="/institutions/$institutionId" params={{ institutionId }}>
              Institución
            </BackLink>
          ) : (
            <BackLink to="/institutions">Instituciones</BackLink>
          )
        }
        title={attributes.name}
        description={attributes.description || "Sin descripción."}
        actions={
          <>
            <StatusBadge active={attributes.active} activeLabel="Activo" inactiveLabel="Inactivo" />
            <Button
              variant="outline"
              size="sm"
              disabled={!attributes.active || !institutionId}
              onClick={() => {
                setBatchCreated(0);
                setBatching(true);
              }}
            >
              Alta en tanda
            </Button>
            <Button variant="outline" size="sm" onClick={() => setEditing(true)}>
              Editar
            </Button>
            <Button
              variant="ghost"
              size="sm"
              disabled={!attributes.active}
              onClick={() => setDeactivating(true)}
            >
              Desactivar
            </Button>
          </>
        }
      />

      {batchCreated > 0 ? (
        <p className="text-sm">
          {batchCreated === 1
            ? `Se registró 1 deportista, quedó afiliado a ${institutionName ?? "la institución"} y se añadió a la plantilla.`
            : `Se registraron ${batchCreated} deportistas, quedaron afiliados a ${institutionName ?? "la institución"} y se añadieron a la plantilla.`}{" "}
          <Link to="/athletes" className="underline underline-offset-4">
            Ver deportistas
          </Link>
          .
        </p>
      ) : null}

      <section className="space-y-3">
        <h2 className="text-sm font-medium">Identidad</h2>
        <dl className="grid gap-3 text-sm sm:grid-cols-[8rem_1fr]">
          <dt className="text-muted-foreground">Institución</dt>
          <dd>
            {institutionId ? (
              <Link
                to="/institutions/$institutionId"
                params={{ institutionId }}
                className="font-medium underline-offset-4 hover:underline"
              >
                {institutionName ?? "Ver institución"}
              </Link>
            ) : (
              "—"
            )}
          </dd>
        </dl>
      </section>

      <section className="space-y-3">
        <div className="space-y-0.5">
          <h2 className="text-sm font-medium">Plantilla actual</h2>
          <p className="text-muted-foreground text-xs">
            Los deportistas registrados en este equipo.
          </p>
        </div>

        <ListToolbar
          state={rosterState}
          busy={roster.isFetching}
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

        {roster.error ? (
          <ErrorNotice error={roster.error} onRetry={() => roster.refetch()} />
        ) : null}
        {roster.isPending ? <TableSkeleton rows={3} /> : null}

        {roster.data ? (
          <DataTable<AthleteAttributes & { id: string }>
            rows={roster.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
            getKey={(row) => row.id}
            filtered={rosterState.hasFilters}
            onClear={rosterState.clearFilters}
            empty="Este equipo todavía no tiene deportistas."
            emptyHint="Registra varios deportistas en tanda para que aparezcan en la plantilla."
            emptyAction={
              <Button
                size="sm"
                disabled={!attributes.active || !institutionId}
                onClick={() => {
                  setBatchCreated(0);
                  setBatching(true);
                }}
              >
                Alta en tanda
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

        {roster.data ? (
          <Pagination
            page={rosterState.page}
            last={lastPage(roster.data)}
            total={totalOf(roster.data)}
            onPage={rosterState.setPage}
          />
        ) : null}
      </section>

      <NamedResourceDialog
        open={editing}
        onOpenChange={setEditing}
        title="Editar equipo"
        description="El equipo sigue perteneciendo a la misma institución."
        initial={{ name: attributes.name, description: attributes.description }}
        submitLabel="Guardar equipo"
        isPending={update.isPending}
        error={update.error}
        onSubmit={(values) => update.mutate(values)}
      />

      <BatchAthleteDialog
        open={batching}
        onOpenChange={setBatching}
        institutionName={institutionName ?? "la institución del equipo"}
        submitLabel="Registrar deportistas"
        isPending={batch.isPending}
        error={batch.error}
        onSubmit={(values) => batch.mutate(values)}
      />

      <ConfirmDialog
        open={deactivating}
        onOpenChange={setDeactivating}
        title={`¿Desactivar ${attributes.name}?`}
        description="Los equipos inactivos siguen en el catálogo pero desaparecen de los selectores. La API no permite reactivarlos, así que es irreversible."
        confirmLabel="Desactivar"
        isPending={deactivate.isPending}
        error={deactivate.error}
        onConfirm={() => deactivate.mutate()}
      />
    </div>
  );
}
