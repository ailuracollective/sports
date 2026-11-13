import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useParams } from "@tanstack/react-router";
import { useState } from "react";

import { DataTable } from "@/components/app/data-table";
import { ListToolbar, Pagination, useListSearch } from "@/components/app/list-controls";
import { MediaUploadSheet } from "@/components/app/media-upload-sheet";
import {
  BackLink,
  ErrorNotice,
  PageHeader,
  PageSkeleton,
  TableSkeleton,
} from "@/components/app/page";
import { RecordImage } from "@/components/app/record-image";
import { StatusBadge } from "@/components/app/status-badge";
import { Button } from "@/components/shadcn/button";
import { lastPage, totalOf } from "@/lib/api/list";
import { mediaOf } from "@/lib/api/media";
import { ageAt, displayName, formatCalendarDate } from "@/lib/format";
import { institutions } from "@/features/organization/api";
import { relationshipId } from "@/lib/api/jsonapi";
import { organizationKeys } from "@/features/organization/queries";
import { useActiveSeason } from "@/features/seasons/queries";
import { athletes, type AffiliationAttributes } from "../api";
import {
  AssignAffiliationDialog,
  EndAffiliationDialog,
  type AssignAffiliationValues,
  type EndAffiliationValues,
} from "../components/affiliation-dialog";
import { AthleteDialog, type AthleteInput } from "../components/athlete-dialog";
import { athleteKeys } from "../queries";

type AffiliationRow = AffiliationAttributes & { id: string; institutionId?: string };

function initials(name: string) {
  const parts = name.trim().split(/\s+/).slice(0, 2);
  return parts.map((part) => part[0]?.toUpperCase() ?? "").join("") || "?";
}

export function AthleteDetailPage() {
  const { athleteId } = useParams({ from: "/_app/athletes/$athleteId" });
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [assigning, setAssigning] = useState(false);
  const [ending, setEnding] = useState(false);
  const state = useListSearch({ sort: "-start_date" });
  const activeSeason = useActiveSeason();

  const athlete = useQuery({
    queryKey: athleteKeys.athlete(athleteId),
    queryFn: () => athletes.get(athleteId),
  });
  const institutionList = useQuery({
    queryKey: organizationKeys.allInstitutions,
    queryFn: institutions.all,
  });
  const affiliationList = useQuery({
    queryKey: athleteKeys.affiliationList(athleteId, state.query),
    queryFn: () => athletes.affiliations(athleteId, state.query),
    placeholderData: keepPreviousData,
  });
  const currentQuery = useQuery({
    queryKey: athleteKeys.affiliationList(athleteId, {
      page: 1,
      size: 10,
      sort: "-start_date",
    }),
    queryFn: () => athletes.affiliations(athleteId, { page: 1, size: 10, sort: "-start_date" }),
  });

  const current = currentQuery.data?.data
    .map((item) => ({
      ...item.attributes,
      id: item.id,
      institutionId: relationshipId(item.relationships, "institution"),
    }))
    .find((item) => item.end_date === null);

  const update = useMutation({
    mutationFn: (values: AthleteInput) => athletes.update(athleteId, values),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: athleteKeys.athlete(athleteId) });
      await queryClient.invalidateQueries({ queryKey: athleteKeys.athletes });
      setEditing(false);
    },
  });

  const assign = useMutation({
    mutationFn: (values: AssignAffiliationValues) =>
      athletes.assign(athleteId, {
        institution_id: values.institutionId,
        start_date: values.start_date,
      }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: athleteKeys.affiliations(athleteId) });
      setAssigning(false);
    },
  });

  const end = useMutation({
    mutationFn: (values: EndAffiliationValues) => {
      if (!current) return Promise.reject(new Error("No hay una afiliación activa."));
      return athletes.end(athleteId, current.id, values.end_date);
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: athleteKeys.affiliations(athleteId) });
      setEnding(false);
    },
  });

  if (athlete.isPending) return <PageSkeleton />;
  if (athlete.error) {
    return <ErrorNotice error={athlete.error} onRetry={() => athlete.refetch()} />;
  }

  const attributes = athlete.data.data.attributes;
  const institutionNames = new Map(
    institutionList.data?.data.map((item) => [item.id, item.attributes.name]) ?? [],
  );
  const activeInstitutions =
    institutionList.data?.data
      .filter((item) => item.attributes.active && item.id !== current?.institutionId)
      .map((item) => ({ id: item.id, name: item.attributes.name })) ?? [];
  const canAssign =
    !institutionList.isPending && activeInstitutions.length > 0 && !currentQuery.isPending;

  const rows: AffiliationRow[] =
    affiliationList.data?.data.map((item) => ({
      ...item.attributes,
      id: item.id,
      institutionId: relationshipId(item.relationships, "institution"),
    })) ?? [];

  const season = activeSeason.active;
  const age =
    season && attributes.birth_date
      ? ageAt(attributes.birth_date, season.attributes.age_reference_date)
      : undefined;
  const juvenile =
    age !== undefined && season?.attributes.juvenile_max_age != null
      ? age <= season.attributes.juvenile_max_age
      : undefined;
  const fullName = displayName(attributes.name, attributes.first_name, attributes.last_name);

  return (
    <div className="space-y-5">
      <PageHeader
        back={<BackLink to="/athletes">Jugadores</BackLink>}
        leading={
          <RecordImage
            src={mediaOf(attributes.media, "photo")?.url}
            alt={fullName}
            size={96}
            aspect="portrait"
            fallback={
              <span className="page-title text-2xl font-semibold">{initials(fullName)}</span>
            }
          />
        }
        title={fullName}
        meta={season?.attributes.name ?? "SIN TEMPORADA"}
        description="Identidad estable entre temporadas, con su historial de instituciones y su categoría calculada sobre la temporada activa."
        badges={
          <>
            {juvenile === true ? (
              <span className="border-success/35 bg-success/10 text-success inline-flex border px-1.5 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase">
                juvenil
              </span>
            ) : juvenile === false ? (
              <span className="border-border bg-muted/30 text-muted-foreground inline-flex border px-1.5 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase">
                no juvenil
              </span>
            ) : (
              <span className="border-warning/35 bg-warning/10 text-warning inline-flex border px-1.5 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase">
                categoría sin definir
              </span>
            )}
            <span className="border-border text-muted-foreground inline-flex border px-1.5 py-0.5 font-mono text-[9px] font-medium tracking-[0.06em] uppercase">
              {attributes.foreigner ? "extranjero" : "nacional"}
            </span>
            {age !== undefined ? (
              <span className="text-muted-foreground font-mono text-[10px]">
                {age} años en {season?.attributes.age_reference_date}
              </span>
            ) : null}
          </>
        }
        actions={
          <>
            <Button variant="outline" onClick={() => setEditing(true)}>
              Editar
            </Button>
            <Button variant="outline" onClick={() => setUploading(true)}>
              Cambiar foto
            </Button>
            {current ? (
              <Button variant="outline" onClick={() => setEnding(true)}>
                Finalizar afiliación
              </Button>
            ) : null}
            <Button disabled={!canAssign} onClick={() => setAssigning(true)}>
              {current ? "Cambiar institución" : "Afiliar institución"}
            </Button>
          </>
        }
      />

      <div className="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_300px]">
        <div className="space-y-4">
          <section className="panel">
            <div className="border-b px-4 py-2.5">
              <h2 className="text-muted-foreground text-[10px] font-semibold tracking-[0.1em] uppercase">
                Identidad
              </h2>
            </div>
            <dl>
              <div className="grid grid-cols-[120px_1fr] gap-2 border-b px-4 py-2.5 text-xs">
                <dt className="text-muted-foreground">Nombres</dt>
                <dd>{attributes.first_name || "—"}</dd>
              </div>
              <div className="grid grid-cols-[120px_1fr] gap-2 border-b px-4 py-2.5 text-xs">
                <dt className="text-muted-foreground">Apellidos</dt>
                <dd>{attributes.last_name || "—"}</dd>
              </div>
              <div className="grid grid-cols-[120px_1fr] gap-2 border-b px-4 py-2.5 text-xs">
                <dt className="text-muted-foreground">Cédula</dt>
                <dd className="font-mono text-[11px]">{attributes.document_number}</dd>
              </div>
              <div className="grid grid-cols-[120px_1fr] gap-2 border-b px-4 py-2.5 text-xs">
                <dt className="text-muted-foreground">Nacimiento</dt>
                <dd className="font-mono text-[11px]">
                  {formatCalendarDate(attributes.birth_date)}
                </dd>
              </div>
              <div className="grid grid-cols-[120px_1fr] gap-2 border-b px-4 py-2.5 text-xs">
                <dt className="text-muted-foreground">Institución actual</dt>
                <dd>
                  {current?.institutionId ? (
                    <Link
                      to="/institutions/$institutionId"
                      params={{ institutionId: current.institutionId }}
                      className="font-medium underline-offset-4 hover:underline"
                    >
                      {institutionNames.get(current.institutionId) ?? "Ver institución"}
                    </Link>
                  ) : (
                    <span className="text-muted-foreground">Sin institución activa</span>
                  )}
                </dd>
              </div>
              <div className="grid grid-cols-[120px_1fr] gap-2 px-4 py-2.5 text-xs">
                <dt className="text-muted-foreground">Temporada</dt>
                <dd className="font-mono text-[11px]">
                  {season
                    ? `${season.attributes.name} · referencia ${season.attributes.age_reference_date}`
                    : "Sin temporada activa"}
                </dd>
              </div>
            </dl>
          </section>

          <section className="space-y-3">
            <div className="space-y-0.5">
              <h2 className="page-title text-xl">Historial de afiliaciones</h2>
              <p className="text-muted-foreground text-[11px]">
                Los periodos cerrados se conservan; solo uno puede estar activo a la vez.
              </p>
              {!institutionList.isPending && activeInstitutions.length === 0 ? (
                <p className="text-muted-foreground text-[11px]">
                  {current ? (
                    "No hay otra institución activa disponible para cambiar."
                  ) : (
                    <>
                      Necesitas una institución activa para afiliar a este jugador.{" "}
                      <Link to="/institutions" className="underline underline-offset-4">
                        Ver instituciones
                      </Link>
                      .
                    </>
                  )}
                </p>
              ) : null}
            </div>

            <ListToolbar state={state} busy={affiliationList.isFetching} />

            {affiliationList.error ? (
              <ErrorNotice
                error={affiliationList.error}
                onRetry={() => affiliationList.refetch()}
              />
            ) : null}
            {affiliationList.isPending ? <TableSkeleton rows={3} /> : null}

            {affiliationList.data ? (
              <DataTable<AffiliationRow>
                rows={rows}
                getKey={(row) => row.id}
                empty="Este jugador todavía no tiene afiliaciones."
                emptyHint="Selecciona una institución y la fecha desde la que pertenece a ella."
                emptyAction={
                  <Button size="sm" disabled={!canAssign} onClick={() => setAssigning(true)}>
                    Afiliar institución
                  </Button>
                }
                columns={[
                  {
                    header: "Institución",
                    cell: (row) =>
                      row.institutionId ? (
                        <Link
                          to="/institutions/$institutionId"
                          params={{ institutionId: row.institutionId }}
                          className="inline-block max-w-md font-medium underline-offset-4 hover:underline"
                        >
                          {institutionNames.get(row.institutionId) ?? "Ver institución"}
                        </Link>
                      ) : (
                        <span className="text-muted-foreground">—</span>
                      ),
                  },
                  {
                    header: "Inicio",
                    cell: (row) => (
                      <span className="font-mono text-[11px]">
                        {formatCalendarDate(row.start_date)}
                      </span>
                    ),
                    className: "w-36",
                  },
                  {
                    header: "Fin",
                    cell: (row) =>
                      row.end_date ? (
                        <span className="font-mono text-[11px]">
                          {formatCalendarDate(row.end_date)}
                        </span>
                      ) : (
                        <StatusBadge active activeLabel="Actual" inactiveLabel="Cerrada" />
                      ),
                    className: "w-36",
                  },
                ]}
              />
            ) : null}

            {affiliationList.data ? (
              <Pagination
                page={state.page}
                last={lastPage(affiliationList.data)}
                total={totalOf(affiliationList.data)}
                onPage={state.setPage}
              />
            ) : null}
          </section>
        </div>

        <aside className="space-y-4">
          <div className="panel">
            <div className="border-b px-4 py-2.5">
              <h2 className="text-muted-foreground text-[10px] font-semibold tracking-[0.1em] uppercase">
                Ficha del jugador
              </h2>
            </div>
            <dl>
              <div className="grid grid-cols-[100px_1fr] gap-2 border-b px-4 py-2 text-xs">
                <dt className="text-muted-foreground">Afiliación</dt>
                <dd>{current?.institutionId ? "Activa" : "Sin afiliación"}</dd>
              </div>
              <div className="grid grid-cols-[100px_1fr] gap-2 border-b px-4 py-2 text-xs">
                <dt className="text-muted-foreground">Categoría</dt>
                <dd>
                  {juvenile === true
                    ? "Juvenil"
                    : juvenile === false
                      ? "No juvenil"
                      : "Sin definir"}
                </dd>
              </div>
              <div className="grid grid-cols-[100px_1fr] gap-2 px-4 py-2 text-xs">
                <dt className="text-muted-foreground">Edad</dt>
                <dd>{age !== undefined ? `${age} años` : "—"}</dd>
              </div>
            </dl>
            <p className="border-t bg-muted/30 p-3 text-[11px] text-muted-foreground">
              La categoría es calculada: edad en la fecha de referencia de la temporada contra el
              umbral juvenil definido en esa temporada.
            </p>
          </div>
        </aside>
      </div>

      <AthleteDialog
        open={editing}
        onOpenChange={setEditing}
        title="Editar jugador"
        initial={{
          first_name: attributes.first_name,
          last_name: attributes.last_name,
          document_number: attributes.document_number,
          foreigner: attributes.foreigner,
          birth_date: attributes.birth_date,
        }}
        submitLabel="Guardar jugador"
        isPending={update.isPending}
        error={update.error}
        onSubmit={(values) => update.mutate(values)}
      />

      <MediaUploadSheet
        open={uploading}
        onOpenChange={setUploading}
        title="Cambiar foto del jugador"
        description="La foto se muestra en el perfil."
        submitLabel="Subir foto"
        currentUrl={mediaOf(attributes.media, "photo")?.url}
        aspect="portrait"
        onRequestUpload={(file) => athletes.requestPhotoUpload(athleteId, file.type, file.size)}
        onConfirm={() => athletes.confirmPhoto(athleteId)}
        onUploaded={() => {
          void queryClient.invalidateQueries({ queryKey: athleteKeys.athlete(athleteId) });
          void queryClient.invalidateQueries({ queryKey: athleteKeys.athletes });
        }}
      />

      <AssignAffiliationDialog
        open={assigning}
        onOpenChange={setAssigning}
        title={current ? "Cambiar institución" : "Afiliar institución"}
        description={
          current
            ? "El periodo anterior se cierra el día antes de la nueva fecha de inicio."
            : "El jugador quedará afiliado a la institución desde la fecha de inicio."
        }
        institutions={activeInstitutions}
        submitLabel={current ? "Cambiar institución" : "Afiliar institución"}
        isPending={assign.isPending}
        error={assign.error}
        onSubmit={(values) => assign.mutate(values)}
      />

      <EndAffiliationDialog
        open={ending}
        onOpenChange={setEnding}
        minDate={current?.start_date}
        isPending={end.isPending}
        error={end.error}
        onSubmit={(values) => end.mutate(values)}
      />
    </div>
  );
}
