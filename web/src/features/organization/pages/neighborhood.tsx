import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useParams } from "@tanstack/react-router";
import { useState } from "react";

import {
  NamedResourceDialog,
  type NamedResourceInput,
} from "@/components/app/named-resource-dialog";
import { BackLink, ErrorNotice, PageHeader, PageSkeleton } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { neighborhoods } from "../api";
import { organizationKeys } from "../queries";

export function NeighborhoodDetailPage() {
  const { neighborhoodId } = useParams({ from: "/_app/neighborhoods/$neighborhoodId" });
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);

  const neighborhood = useQuery({
    queryKey: organizationKeys.neighborhood(neighborhoodId),
    queryFn: () => neighborhoods.get(neighborhoodId),
  });

  const update = useMutation({
    mutationFn: (values: NamedResourceInput) => neighborhoods.update(neighborhoodId, values),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: organizationKeys.neighborhood(neighborhoodId),
      });
      await queryClient.invalidateQueries({ queryKey: organizationKeys.neighborhoods });
      setEditing(false);
    },
  });

  if (neighborhood.isPending) return <PageSkeleton />;
  if (neighborhood.error) {
    return <ErrorNotice error={neighborhood.error} onRetry={() => neighborhood.refetch()} />;
  }

  const attributes = neighborhood.data.data.attributes;

  return (
    <div className="space-y-6">
      <PageHeader
        back={<BackLink to="/neighborhoods">Barrios</BackLink>}
        title={attributes.name}
        description={attributes.description || "Sin descripción."}
        actions={
          <Button variant="outline" size="sm" onClick={() => setEditing(true)}>
            Editar
          </Button>
        }
      />

      <NamedResourceDialog
        open={editing}
        onOpenChange={setEditing}
        title="Editar barrio"
        initial={{ name: attributes.name, description: attributes.description }}
        submitLabel="Guardar barrio"
        isPending={update.isPending}
        error={update.error}
        onSubmit={(values) => update.mutate(values)}
      />
    </div>
  );
}
