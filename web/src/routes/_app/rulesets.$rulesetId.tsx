import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, createFileRoute } from "@tanstack/react-router";
import { useState } from "react";

import { CapabilityEditor } from "@/components/app/capability-editor";
import { DataTable } from "@/components/app/data-table";
import { ErrorNotice, PageHeader, PageSkeleton, TableSkeleton } from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { Button } from "@/components/shadcn/button";
import { Spinner } from "@/components/shadcn/spinner";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/shadcn/dialog";
import { queryKeys } from "@/lib/api/queries";
import type { CapabilityValue, RulesetVersionAttributes } from "@/lib/api/resources";
import { capabilities, rulesets } from "@/lib/api/resources";
import { formatDateTime, formatState } from "@/lib/format";

export const Route = createFileRoute("/_app/rulesets/$rulesetId")({
  head: () => ({ meta: [{ title: "Reglamento · Sports" }] }),
  component: RulesetDetailPage,
});

function RulesetDetailPage() {
  const { rulesetId } = Route.useParams();
  const queryClient = useQueryClient();
  const [creating, setCreating] = useState(false);
  const [values, setValues] = useState<CapabilityValue[]>([]);

  const ruleset = useQuery({
    queryKey: queryKeys.ruleset(rulesetId),
    queryFn: () => rulesets.get(rulesetId),
  });
  const versions = useQuery({
    queryKey: queryKeys.rulesetVersions(rulesetId),
    queryFn: () => rulesets.versions(rulesetId),
  });
  const catalog = useQuery({ queryKey: queryKeys.capabilities, queryFn: capabilities.list });

  const createVersion = useMutation({
    mutationFn: () => rulesets.createVersion(rulesetId, values),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: queryKeys.rulesetVersions(rulesetId),
      });
      setValues([]);
      setCreating(false);
    },
  });

  if (ruleset.isPending) return <PageSkeleton />;
  if (ruleset.error) {
    return <ErrorNotice error={ruleset.error} onRetry={() => ruleset.refetch()} />;
  }

  const attributes = ruleset.data.data.attributes;

  return (
    <div className="space-y-6">
      <PageHeader
        title={attributes.name}
        meta={attributes.code}
        description={attributes.description || "Sin descripción."}
        actions={<Button onClick={() => setCreating(true)}>Nueva revisión</Button>}
      />

      <section className="space-y-3">
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <h2 className="text-sm font-medium">Revisiones</h2>
          <p className="text-muted-foreground text-xs">
            Las revisiones en borrador se pueden editar; las publicadas son historial.
          </p>
        </div>

        {versions.error ? (
          <ErrorNotice error={versions.error} onRetry={() => versions.refetch()} />
        ) : null}
        {versions.isPending ? <TableSkeleton rows={3} /> : null}

        {versions.data ? (
          <DataTable<RulesetVersionAttributes & { id: string }>
            rows={versions.data.data.map((item) => ({
              ...item.attributes,
              id: item.id,
            }))}
            getKey={(row) => row.id}
            empty="Todavía no hay revisiones."
            emptyHint="Una revisión contiene las capacidades que se aplican con este reglamento."
            columns={[
              {
                header: "Revisión",
                cell: (row) => (
                  <Link
                    to="/rulesets/$rulesetId/versions/$versionId"
                    params={{ rulesetId, versionId: row.id }}
                    className="font-medium underline-offset-4 hover:underline"
                  >
                    #{row.revision}
                  </Link>
                ),
                className: "w-28 tabular-nums",
              },
              {
                header: "Estado",
                cell: (row) => (
                  <Badge variant={row.state === "draft" ? "outline" : "secondary"}>
                    {formatState(row.state)}
                  </Badge>
                ),
                className: "w-32",
              },
              {
                header: "Capacidades",
                cell: (row) => (
                  <span className="text-muted-foreground tabular-nums">
                    {row.capabilities.length}
                  </span>
                ),
                className: "w-32",
              },
              {
                header: "Actualizado",
                cell: (row) => (
                  <span className="text-muted-foreground tabular-nums">
                    {formatDateTime(row.updated_at)}
                  </span>
                ),
                className: "w-48",
              },
            ]}
          />
        ) : null}
      </section>

      <Dialog open={creating} onOpenChange={setCreating}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Nueva revisión</DialogTitle>
            <DialogDescription>
              Empieza un borrador con las capacidades que debe llevar esta revisión. Puedes editarlo
              hasta que se publique.
            </DialogDescription>
          </DialogHeader>
          <CapabilityEditor
            catalog={catalog.data?.data ?? []}
            value={values}
            onChange={setValues}
          />
          {createVersion.error ? <ErrorNotice error={createVersion.error} /> : null}
          <DialogFooter>
            <Button variant="ghost" onClick={() => setCreating(false)}>
              Cancelar
            </Button>
            <Button disabled={createVersion.isPending} onClick={() => createVersion.mutate()}>
              {createVersion.isPending ? <Spinner /> : null}
              Crear revisión
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
