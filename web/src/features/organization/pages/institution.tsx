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
import { institutions, neighborhoods, teams, type TeamAttributes } from "../api";
import { InstitutionDialog, type InstitutionDialogValues } from "../components/institution-dialog";
import { relationshipId } from "../relationships";
import { organizationKeys } from "../queries";

export function InstitutionDetailPage() {
  const { institutionId } = useParams({ from: "/_app/institutions/$institutionId" });
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [deactivating, setDeactivating] = useState(false);
  const [creatingTeam, setCreatingTeam] = useState(false);
  const teamState = useListState({ sort: "name" });

  const institution = useQuery({
    queryKey: organizationKeys.institution(institutionId),
    queryFn: () => institutions.get(institutionId),
  });
  const neighborhoodList = useQuery({
    queryKey: organizationKeys.allNeighborhoods,
    queryFn: neighborhoods.all,
  });
  const teamList = useQuery({
    queryKey: organizationKeys.teamList(institutionId, teamState.query),
    queryFn: () => teams.list(institutionId, teamState.query),
    placeholderData: keepPreviousData,
  });

  const update = useMutation({
    mutationFn: (values: InstitutionDialogValues) =>
      institutions.update(institutionId, {
        name: values.name,
        description: values.description,
        neighborhood_id: values.neighborhoodId,
      }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: organizationKeys.institution(institutionId),
      });
      await queryClient.invalidateQueries({ queryKey: organizationKeys.institutions });
      setEditing(false);
    },
  });

  const deactivate = useMutation({
    mutationFn: () => institutions.deactivate(institutionId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: organizationKeys.institution(institutionId),
      });
      await queryClient.invalidateQueries({ queryKey: organizationKeys.institutions });
      setDeactivating(false);
    },
  });

  const reactivate = useMutation({
    mutationFn: () => institutions.reactivate(institutionId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: organizationKeys.institution(institutionId),
      });
      await queryClient.invalidateQueries({ queryKey: organizationKeys.institutions });
    },
  });

  const createTeam = useMutation({
    mutationFn: (values: NamedResourceInput) => teams.create(institutionId, values),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: organizationKeys.teams(institutionId),
      });
      setCreatingTeam(false);
    },
  });

  if (institution.isPending) return <PageSkeleton />;
  if (institution.error) {
    return <ErrorNotice error={institution.error} onRetry={() => institution.refetch()} />;
  }

  const attributes = institution.data.data.attributes;
  const currentNeighborhoodId = relationshipId(institution.data.data.relationships, "neighborhood");
  const neighborhoodNames = new Map(
    neighborhoodList.data?.data.map((item) => [item.id, item.attributes.name]) ?? [],
  );
  const neighborhoodOptions =
    neighborhoodList.data?.data.map((item) => ({
      id: item.id,
      name: item.attributes.name,
    })) ?? [];

  return (
    <div className="space-y-6">
      <PageHeader
        back={<BackLink to="/institutions">Instituciones</BackLink>}
        title={attributes.name}
        description={attributes.description || "Sin descripción."}
        actions={
          <>
            <StatusBadge active={attributes.active} activeLabel="Activa" inactiveLabel="Inactiva" />
            <Button variant="outline" size="sm" onClick={() => setEditing(true)}>
              Editar
            </Button>
            {attributes.active ? (
              <Button variant="ghost" size="sm" onClick={() => setDeactivating(true)}>
                Desactivar
              </Button>
            ) : (
              <Button
                variant="outline"
                size="sm"
                disabled={reactivate.isPending}
                onClick={() => reactivate.mutate()}
              >
                Reactivar
              </Button>
            )}
          </>
        }
      />

      {reactivate.error ? <ErrorNotice error={reactivate.error} /> : null}

      <section className="space-y-3">
        <h2 className="text-sm font-medium">Identidad</h2>
        <dl className="grid gap-3 text-sm sm:grid-cols-[8rem_1fr]">
          <dt className="text-muted-foreground">Barrio</dt>
          <dd>
            {currentNeighborhoodId ? (
              <Link
                to="/neighborhoods/$neighborhoodId"
                params={{ neighborhoodId: currentNeighborhoodId }}
                className="font-medium underline-offset-4 hover:underline"
              >
                {neighborhoodNames.get(currentNeighborhoodId) ?? "Ver barrio"}
              </Link>
            ) : (
              <span className="text-muted-foreground">Sin barrio</span>
            )}
          </dd>
        </dl>
      </section>

      <section className="space-y-3">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="space-y-0.5">
            <h2 className="text-sm font-medium">Equipos</h2>
            <p className="text-muted-foreground text-xs">
              Los equipos que pertenecen a esta institución.
            </p>
          </div>
          <Button
            variant="outline"
            size="sm"
            disabled={!attributes.active}
            onClick={() => setCreatingTeam(true)}
          >
            Nuevo equipo
          </Button>
        </div>

        <ListToolbar
          state={teamState}
          busy={teamList.isFetching}
          filters={[{ field: "name", label: "Nombre" }]}
          sortOptions={[
            { value: "name", label: "Nombre" },
            { value: "-created_at", label: "Más recientes" },
          ]}
        />

        {teamList.error ? (
          <ErrorNotice error={teamList.error} onRetry={() => teamList.refetch()} />
        ) : null}
        {teamList.isPending ? <TableSkeleton rows={3} /> : null}

        {teamList.data ? (
          <DataTable<TeamAttributes & { id: string }>
            rows={teamList.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
            getKey={(row) => row.id}
            filtered={teamState.hasFilters}
            onClear={teamState.clearFilters}
            empty="Esta institución todavía no tiene equipos."
            emptyHint="Crea el primer equipo para que pueda competir cuando se registren las inscripciones."
            emptyAction={
              <Button size="sm" disabled={!attributes.active} onClick={() => setCreatingTeam(true)}>
                Nuevo equipo
              </Button>
            }
            columns={[
              {
                header: "Nombre",
                cell: (row) => (
                  <Link
                    to="/teams/$teamId"
                    params={{ teamId: row.id }}
                    className="inline-block max-w-md font-medium underline-offset-4 hover:underline"
                  >
                    <Hint label={row.name} className="block truncate">
                      {row.name}
                    </Hint>
                  </Link>
                ),
              },
              {
                header: "Estado",
                cell: (row) => (
                  <StatusBadge active={row.active} activeLabel="Activo" inactiveLabel="Inactivo" />
                ),
                className: "w-auto sm:w-28",
              },
            ]}
          />
        ) : null}

        {teamList.data ? (
          <Pagination
            page={teamState.page}
            last={lastPage(teamList.data)}
            total={totalOf(teamList.data)}
            onPage={teamState.setPage}
          />
        ) : null}
      </section>

      <InstitutionDialog
        open={editing}
        onOpenChange={setEditing}
        title="Editar institución"
        initial={{
          name: attributes.name,
          description: attributes.description,
          neighborhoodId: currentNeighborhoodId,
        }}
        neighborhoods={neighborhoodOptions}
        submitLabel="Guardar institución"
        isPending={update.isPending}
        error={update.error}
        onSubmit={(values) => update.mutate(values)}
      />

      <ConfirmDialog
        open={deactivating}
        onOpenChange={setDeactivating}
        title={`¿Desactivar ${attributes.name}?`}
        description="La institución sigue en el catálogo pero desaparece de los selectores. Sus equipos no se desactivan; puedes desactivarlos por separado. Puedes reactivar la institución después."
        confirmLabel="Desactivar"
        isPending={deactivate.isPending}
        error={deactivate.error}
        onConfirm={() => deactivate.mutate()}
      />

      <NamedResourceDialog
        open={creatingTeam}
        onOpenChange={setCreatingTeam}
        title="Nuevo equipo"
        description="El equipo pertenecerá a esta institución."
        submitLabel="Crear equipo"
        isPending={createTeam.isPending}
        error={createTeam.error}
        onSubmit={(values) => createTeam.mutate(values)}
      />
    </div>
  );
}
