import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, createFileRoute } from "@tanstack/react-router";
import { useState } from "react";

import {
  NamedResourceDialog,
  type NamedResourceInput,
} from "@/components/app/named-resource-dialog";
import { ErrorNotice, Loading, PageHeader } from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { Button } from "@/components/shadcn/button";
import { queryKeys } from "@/lib/api/queries";
import { modalities } from "@/lib/api/resources";

export const Route = createFileRoute("/_app/modalities/$modalityId")({
  component: ModalityDetailPage,
});

function ModalityDetailPage() {
  const { modalityId } = Route.useParams();
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);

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
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.modality(modalityId) }),
  });

  if (modality.isPending) return <Loading />;
  if (modality.error) return <ErrorNotice error={modality.error} />;

  const attributes = modality.data.data.attributes;
  const relationship = modality.data.data.relationships?.discipline;
  const disciplineId =
    relationship && "data" in relationship && relationship.data && !Array.isArray(relationship.data)
      ? relationship.data.id
      : undefined;

  return (
    <div className="space-y-6">
      <PageHeader
        title={attributes.name}
        description={`${attributes.code} · ${attributes.source}`}
        actions={
          <>
            <Badge variant={attributes.active ? "default" : "outline"}>
              {attributes.active ? "active" : "inactive"}
            </Badge>
            <Button variant="outline" size="sm" onClick={() => setEditing(true)}>
              Edit
            </Button>
            <Button
              variant="ghost"
              size="sm"
              disabled={!attributes.active || deactivate.isPending}
              onClick={() => {
                if (window.confirm("Deactivate this modality?")) deactivate.mutate();
              }}
            >
              Deactivate
            </Button>
            {disciplineId ? (
              <Link
                to="/disciplines/$disciplineId"
                params={{ disciplineId }}
                className="text-muted-foreground text-sm hover:underline"
              >
                Back
              </Link>
            ) : null}
          </>
        }
      />

      {deactivate.error ? <ErrorNotice error={deactivate.error} /> : null}

      <p className="text-muted-foreground text-sm">{attributes.description || "No description."}</p>

      <NamedResourceDialog
        open={editing}
        onOpenChange={setEditing}
        title="Edit modality"
        initial={{ name: attributes.name, description: attributes.description }}
        submitLabel="Save modality"
        isPending={update.isPending}
        error={update.error}
        onSubmit={(values) => update.mutate(values)}
      />
    </div>
  );
}
