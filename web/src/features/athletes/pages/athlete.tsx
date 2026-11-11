import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useParams } from "@tanstack/react-router";
import { useState } from "react";

import { DataTable } from "@/components/app/data-table";
import { ListToolbar, Pagination, useListState } from "@/components/app/list-controls";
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
import { institutions } from "@/features/organization/api";
import { relationshipId } from "@/features/organization/relationships";
import { organizationKeys } from "@/features/organization/queries";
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

export function AthleteDetailPage() {
  const { athleteId } = useParams({ from: "/_app/athletes/$athleteId" });
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [assigning, setAssigning] = useState(false);
  const [ending, setEnding] = useState(false);
  const state = useListState({ sort: "-start_date" });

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

  return (
    <div className="space-y-6">
      <PageHeader
        back={<BackLink to="/athletes">Deportistas</BackLink>}
        title={attributes.name}
        description="Identidad estable entre temporadas, con su historial de instituciones."
        actions={
          <>
            <Button variant="outline" size="sm" onClick={() => setEditing(true)}>
              Editar
            </Button>
            {current ? (
              <Button variant="outline" size="sm" onClick={() => setEnding(true)}>
                Finalizar afiliación
              </Button>
            ) : null}
            <Button size="sm" disabled={!canAssign} onClick={() => setAssigning(true)}>
              {current ? "Cambiar institución" : "Afiliar institución"}
            </Button>
          </>
        }
      />

      <section className="space-y-3">
        <h2 className="text-sm font-medium">Identidad</h2>
        <dl className="grid gap-3 text-sm sm:grid-cols-[10rem_1fr]">
          <dt className="text-muted-foreground">Número de cédula</dt>
          <dd className="tabular-nums">
            {attributes.document_number}
            {attributes.foreigner ? (
              <span className="text-muted-foreground ml-2 text-xs">Extranjero</span>
            ) : null}
          </dd>
          <dt className="text-muted-foreground">Fecha de nacimiento</dt>
          <dd className="tabular-nums">{formatCalendarDate(attributes.birth_date)}</dd>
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
        </dl>
      </section>

      <section className="space-y-3">
        <div className="space-y-0.5">
          <h2 className="text-sm font-medium">Historial de afiliaciones</h2>
          <p className="text-muted-foreground text-xs">
            Los periodos cerrados se conservan; solo uno puede estar activo a la vez.
          </p>
          {!institutionList.isPending && activeInstitutions.length === 0 ? (
            <p className="text-muted-foreground text-xs">
              {current ? (
                "No hay otra institución activa disponible para cambiar."
              ) : (
                <>
                  Necesitas una institución activa para afiliar a este deportista.{" "}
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
          <ErrorNotice error={affiliationList.error} onRetry={() => affiliationList.refetch()} />
        ) : null}
        {affiliationList.isPending ? <TableSkeleton rows={3} /> : null}

        {affiliationList.data ? (
          <DataTable<AffiliationRow>
            rows={rows}
            getKey={(row) => row.id}
            empty="Este deportista todavía no tiene afiliaciones."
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
                  <span className="tabular-nums">{formatCalendarDate(row.start_date)}</span>
                ),
                className: "w-36",
              },
              {
                header: "Fin",
                cell: (row) =>
                  row.end_date ? (
                    <span className="tabular-nums">{formatCalendarDate(row.end_date)}</span>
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

      <AthleteDialog
        open={editing}
        onOpenChange={setEditing}
        title="Editar deportista"
        initial={{
          name: attributes.name,
          document_number: attributes.document_number,
          foreigner: attributes.foreigner,
          birth_date: attributes.birth_date,
        }}
        submitLabel="Guardar deportista"
        isPending={update.isPending}
        error={update.error}
        onSubmit={(values) => update.mutate(values)}
      />

      <AssignAffiliationDialog
        open={assigning}
        onOpenChange={setAssigning}
        title={current ? "Cambiar institución" : "Afiliar institución"}
        description={
          current
            ? "El periodo anterior se cierra el día antes de la nueva fecha de inicio."
            : "El deportista quedará afiliado a la institución desde la fecha de inicio."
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
