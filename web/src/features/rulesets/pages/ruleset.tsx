import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useParams } from "@tanstack/react-router";
import { useState } from "react";

import { DataTable } from "@/components/app/data-table";
import { ScrollArea } from "@/components/shadcn/scroll-area";
import { ListToolbar, Pagination, useListSearch } from "@/components/app/list-controls";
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
import { capabilities } from "@/features/capabilities/api";
import { capabilityKeys } from "@/features/capabilities/queries";
import { lastPage, totalOf } from "@/lib/api/list";
import { formatDateTime, formatState } from "@/lib/format";
import { rulesets, type CapabilityValue, type RulesetVersionAttributes } from "../api";
import { rulesetKeys } from "../queries";
import { CapabilityEditor } from "../components/capability-editor";

export function RulesetDetailPage() {
  const { rulesetId } = useParams({ from: "/_app/rulesets/$rulesetId" });
  const queryClient = useQueryClient();
  const [creating, setCreating] = useState(false);
  const [values, setValues] = useState<CapabilityValue[]>([]);
  const versionState = useListSearch({ sort: "-revision" });

  const ruleset = useQuery({
    queryKey: rulesetKeys.detail(rulesetId),
    queryFn: () => rulesets.get(rulesetId),
  });
  const versions = useQuery({
    queryKey: rulesetKeys.versionList(rulesetId, versionState.query),
    queryFn: () => rulesets.versions(rulesetId, versionState.query),
    placeholderData: keepPreviousData,
  });
  const catalog = useQuery({ queryKey: capabilityKeys.catalog, queryFn: capabilities.all });

  const createVersion = useMutation({
    mutationFn: () => rulesets.createVersion(rulesetId, values),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: rulesetKeys.versions(rulesetId),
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

        <ListToolbar
          state={versionState}
          busy={versions.isFetching}
          sortOptions={[
            { value: "-revision", label: "Revisión más reciente" },
            { value: "revision", label: "Revisión más antigua" },
          ]}
        />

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
                className: "w-20 tabular-nums sm:w-28",
              },
              {
                header: "Estado",
                cell: (row) => (
                  <Badge variant={row.state === "draft" ? "outline" : "secondary"}>
                    {formatState(row.state)}
                  </Badge>
                ),
                className: "w-auto sm:w-32",
              },
              {
                header: "Capacidades",
                cell: (row) => (
                  <span className="text-muted-foreground tabular-nums">
                    {row.capabilities.length}
                  </span>
                ),
                className: "hidden w-32 sm:table-cell",
              },
              {
                header: "Actualizado",
                cell: (row) => (
                  <span className="text-muted-foreground tabular-nums">
                    {formatDateTime(row.updated_at)}
                  </span>
                ),
                className: "hidden w-48 md:table-cell",
              },
            ]}
          />
        ) : null}

        {versions.data ? (
          <Pagination
            page={versionState.page}
            last={lastPage(versions.data)}
            total={totalOf(versions.data)}
            onPage={versionState.setPage}
          />
        ) : null}
      </section>

      <Dialog open={creating} onOpenChange={setCreating}>
        <DialogContent className="max-h-[calc(100svh-2rem)] grid-rows-[auto_minmax(0,1fr)_auto] overflow-hidden">
          <DialogHeader>
            <DialogTitle>Nueva revisión</DialogTitle>
            <DialogDescription>
              Empieza un borrador con las capacidades que debe llevar esta revisión. Puedes editarlo
              hasta que se publique.
            </DialogDescription>
          </DialogHeader>
          <div className="flex min-h-0 flex-col gap-3">
            <ScrollArea className="max-h-[calc(100svh-17rem)] min-h-0 flex-1">
              <CapabilityEditor
                catalog={catalog.data?.data ?? []}
                value={values}
                onChange={setValues}
                loading={catalog.isPending}
              />
            </ScrollArea>
            {createVersion.error ? <ErrorNotice error={createVersion.error} /> : null}
          </div>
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
