import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useState } from "react";

import { ConfirmDialog } from "@/components/app/confirm-dialog";
import {
  NamedResourceDialog,
  type NamedResourceInput,
} from "@/components/app/named-resource-dialog";
import { BackLink, ErrorNotice, PageHeader, PageSkeleton } from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { Button } from "@/components/shadcn/button";
import { queryKeys } from "@/lib/api/queries";
import { modalities } from "@/lib/api/resources";

export const Route = createFileRoute("/_app/modalities/$modalityId")({
  head: () => ({ meta: [{ title: "Modalidad · Sports" }] }),
  component: ModalityDetailPage,
});

function ModalityDetailPage() {
  const { modalityId } = Route.useParams();
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [deactivating, setDeactivating] = useState(false);

  const modality = useQuery({
    queryKey: queryKeys.modality(modalityId),
    queryFn: () => modalities.get(modalityId),
  });

  const update = useMutation({
    mutationFn: (values: NamedResourceInput) => modalities.update(modalityId, values),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.modality(modalityId) });
      setEditing(false);
    },
  });

  const deactivate = useMutation({
    mutationFn: () => modalities.deactivate(modalityId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.modality(modalityId) });
      setDeactivating(false);
    },
  });

  if (modality.isPending) return <PageSkeleton />;
  if (modality.error) {
    return <ErrorNotice error={modality.error} onRetry={() => modality.refetch()} />;
  }

  const attributes = modality.data.data.attributes;
  const relationship = modality.data.data.relationships?.discipline;
  const disciplineId =
    relationship && "data" in relationship && relationship.data && !Array.isArray(relationship.data)
      ? relationship.data.id
      : undefined;

  return (
    <div className="space-y-6">
      <PageHeader
        back={
          disciplineId ? (
            <BackLink to="/disciplines/$disciplineId" params={{ disciplineId }}>
              Disciplina
            </BackLink>
          ) : undefined
        }
        title={attributes.name}
        meta={attributes.code}
        description={attributes.description || "Sin descripción."}
        actions={
          <>
            <Badge variant={attributes.active ? "secondary" : "outline"}>
              {attributes.active ? "Activa" : "Inactiva"}
            </Badge>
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

      <NamedResourceDialog
        open={editing}
        onOpenChange={setEditing}
        title="Editar modalidad"
        initial={{ name: attributes.name, description: attributes.description }}
        submitLabel="Guardar modalidad"
        isPending={update.isPending}
        error={update.error}
        onSubmit={(values) => update.mutate(values)}
      />

      <ConfirmDialog
        open={deactivating}
        onOpenChange={setDeactivating}
        title={`¿Desactivar ${attributes.name}?`}
        description="Las modalidades inactivas siguen en el catálogo pero desaparecen de los selectores. La API no tiene endpoint para reactivarlas, así que es irreversible."
        confirmLabel="Desactivar"
        isPending={deactivate.isPending}
        error={deactivate.error}
        onConfirm={() => deactivate.mutate()}
      />
    </div>
  );
}
