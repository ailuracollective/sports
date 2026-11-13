import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useParams } from "@tanstack/react-router";
import { useState } from "react";

import { ConfirmDialog } from "@/components/app/confirm-dialog";
import { DataTable } from "@/components/app/data-table";
import { Hint } from "@/components/app/hint";
import { ListToolbar, Pagination, useListSearch } from "@/components/app/list-controls";
import { MediaUploadSheet } from "@/components/app/media-upload-sheet";
import { RecordImage } from "@/components/app/record-image";
import { NamedResourceSheet, type NamedResourceInput } from "@/components/app/named-resource-sheet";
import {
  BackLink,
  ErrorNotice,
  PageHeader,
  PageSkeleton,
  TableSkeleton,
} from "@/components/app/page";
import { StatusBadge } from "@/components/app/status-badge";
import { Button } from "@/components/shadcn/button";
import { HugeiconsIcon } from "@hugeicons/react";
import { Shirt01Icon } from "@hugeicons/core-free-icons";
import { lastPage, totalOf } from "@/lib/api/list";
import { mediaOf } from "@/lib/api/media";
import { displayName, formatCalendarDate } from "@/lib/format";
import { athletes, type AthleteAttributes } from "@/features/athletes/api";
import {
  BatchAthleteSheet,
  type BatchAthleteValues,
} from "@/features/athletes/components/batch-athlete-sheet";
import { athleteKeys } from "@/features/athletes/queries";
import { institutions, teams } from "../api";
import { relationshipId } from "../relationships";
import { organizationKeys } from "../queries";

// react-doctor-disable-next-line react-doctor/no-high-complexity-react-function
export function TeamDetailPage() {
  const { teamId } = useParams({ from: "/_app/teams/$teamId" });
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [deactivating, setDeactivating] = useState(false);
  const [batching, setBatching] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [batchCreated, setBatchCreated] = useState(0);
  const rosterState = useListSearch({
    sort: "name",
    filterFields: { document: "document_number" },
  });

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
      await queryClient.invalidateQueries({ queryKey: organizationKeys.allTeamsRoot });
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
      await queryClient.invalidateQueries({ queryKey: organizationKeys.allTeamsRoot });
      if (institutionId) {
        await queryClient.invalidateQueries({ queryKey: organizationKeys.teams(institutionId) });
      }
      setDeactivating(false);
    },
  });

  const batch = useMutation({
    mutationFn: (values: BatchAthleteValues) =>
      athletes.batch({
        team_id: teamId,
        start_date: values.start_date,
        athletes: values.athletes,
      }),
    onSuccess: async (created) => {
      await queryClient.invalidateQueries({ queryKey: athleteKeys.athletes });
      await queryClient.invalidateQueries({ queryKey: athleteKeys.teamRoster(teamId) });
      await queryClient.invalidateQueries({ queryKey: organizationKeys.allTeamsRoot });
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
            <BackLink to="/teams">Equipos</BackLink>
          )
        }
        leading={
          <RecordImage
            src={mediaOf(attributes.media, "crest")?.url}
            alt={attributes.name}
            size={72}
            fit="contain"
            fallback={
              <HugeiconsIcon icon={Shirt01Icon} strokeWidth={2} className="text-brand size-6" />
            }
          />
        }
        title={attributes.name}
        description={attributes.description || "Sin descripción."}
        badges={
          <StatusBadge active={attributes.active} activeLabel="Activo" inactiveLabel="Inactivo" />
        }
        actions={
          <>
            <Button variant="outline" size="sm" onClick={() => setUploading(true)}>
              Cambiar escudo
            </Button>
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
            ? `Se registró 1 jugador, quedó afiliado a ${institutionName ?? "la institución"} y se añadió a la plantilla.`
            : `Se registraron ${batchCreated} jugadores, quedaron afiliados a ${institutionName ?? "la institución"} y se añadieron a la plantilla.`}{" "}
          <Link to="/athletes" className="underline underline-offset-4">
            Ver jugadores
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
          <p className="text-muted-foreground text-xs">Los jugadores registrados en este equipo.</p>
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
            empty="Este equipo todavía no tiene jugadores."
            emptyHint="Registra varios jugadores en tanda para que aparezcan en la plantilla."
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
                    <Hint
                      label={displayName(row.name, row.first_name, row.last_name)}
                      className="block truncate"
                    >
                      {displayName(row.name, row.first_name, row.last_name)}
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

      <NamedResourceSheet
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

      <MediaUploadSheet
        open={uploading}
        onOpenChange={setUploading}
        title="Cambiar escudo del equipo"
        description="El escudo se muestra en la ficha y en el listado."
        submitLabel="Subir escudo"
        currentUrl={mediaOf(attributes.media, "crest")?.url}
        fit="contain"
        onRequestUpload={(file) => teams.requestCrestUpload(teamId, file.type, file.size)}
        onConfirm={() => teams.confirmCrest(teamId)}
        onUploaded={() => {
          void queryClient.invalidateQueries({ queryKey: organizationKeys.team(teamId) });
          void queryClient.invalidateQueries({ queryKey: organizationKeys.allTeamsRoot });
        }}
      />

      <BatchAthleteSheet
        open={batching}
        onOpenChange={setBatching}
        institutionName={institutionName ?? "la institución del equipo"}
        submitLabel="Registrar jugadores"
        isPending={batch.isPending}
        error={batch.error}
        onSubmit={(values) => batch.mutate(values)}
      />

      <ConfirmDialog
        open={deactivating}
        onOpenChange={setDeactivating}
        title={`¿Desactivar ${attributes.name}?`}
        description="Los equipos inactivos siguen en el catálogo pero desaparecen de los selectores. No se pueden reactivar una vez desactivados."
        confirmLabel="Desactivar"
        isPending={deactivate.isPending}
        error={deactivate.error}
        onConfirm={() => deactivate.mutate()}
      />
    </div>
  );
}
