import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useParams } from "@tanstack/react-router";
import { useState } from "react";

import { ConfirmDialog } from "@/components/app/confirm-dialog";
import {
  NamedResourceDialog,
  type NamedResourceInput,
} from "@/components/app/named-resource-dialog";
import { BackLink, ErrorNotice, PageHeader, PageSkeleton } from "@/components/app/page";
import { StatusBadge } from "@/components/app/status-badge";
import { Button } from "@/components/shadcn/button";
import { institutions, teams } from "../api";
import { relationshipId } from "../relationships";
import { organizationKeys } from "../queries";

export function TeamDetailPage() {
  const { teamId } = useParams({ from: "/_app/teams/$teamId" });
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [deactivating, setDeactivating] = useState(false);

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
