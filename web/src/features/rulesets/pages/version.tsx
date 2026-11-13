import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useParams } from "@tanstack/react-router";
import { useEffect, useState } from "react";

import { ConfirmDialog } from "@/components/app/confirm-dialog";
import { DataTable } from "@/components/app/data-table";
import { Hint } from "@/components/app/hint";
import { ListToolbar, Pagination, useListSearch } from "@/components/app/list-controls";
import {
  BackLink,
  ErrorNotice,
  PageHeader,
  PageSkeleton,
  TableSkeleton,
} from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { Button } from "@/components/shadcn/button";
import { Spinner } from "@/components/shadcn/spinner";
import { capabilities } from "@/features/capabilities/api";
import { capabilityKeys } from "@/features/capabilities/queries";
import { lastPage, totalOf } from "@/lib/api/list";
import { formatDateTime, formatEvent, formatState } from "@/lib/format";
import { rulesetVersions, type CapabilityValue, type RulesetTransitionAttributes } from "../api";
import { rulesetKeys } from "../queries";
import { CapabilityEditor } from "../components/capability-editor";

// react-doctor-disable-next-line react-doctor/no-high-complexity-react-function
export function RulesetVersionPage() {
  const { rulesetId, versionId } = useParams({
    from: "/_app/rulesets/$rulesetId/versions/$versionId",
  });
  const queryClient = useQueryClient();
  const [values, setValues] = useState<CapabilityValue[]>([]);
  const [superseding, setSuperseding] = useState(false);
  const transitionState = useListSearch({ sort: "-created_at" });

  const version = useQuery({
    queryKey: rulesetKeys.version(versionId),
    queryFn: () => rulesetVersions.get(versionId),
  });
  const catalog = useQuery({ queryKey: capabilityKeys.catalog, queryFn: capabilities.all });
  const transitions = useQuery({
    queryKey: rulesetKeys.transitionList(versionId, transitionState.query),
    queryFn: () => rulesetVersions.transitions(versionId, transitionState.query),
    placeholderData: keepPreviousData,
  });

  const loaded = version.data?.data.attributes;
  useEffect(() => {
    if (loaded) setValues(loaded.capabilities);
  }, [loaded]);

  const invalidate = async () => {
    await queryClient.invalidateQueries({ queryKey: rulesetKeys.version(versionId) });
    await queryClient.invalidateQueries({
      queryKey: rulesetKeys.transitions(versionId),
    });
    await queryClient.invalidateQueries({ queryKey: rulesetKeys.versions(rulesetId) });
  };

  const save = useMutation({
    mutationFn: () =>
      rulesetVersions.update(versionId, version.data?.data.attributes.version ?? 1, values),
    onSuccess: invalidate,
  });

  const action = useMutation({
    mutationFn: (run: () => Promise<unknown>) => run(),
    onSuccess: async () => {
      setSuperseding(false);
      await invalidate();
    },
  });

  if (version.isPending) return <PageSkeleton />;
  if (version.error) {
    return <ErrorNotice error={version.error} onRetry={() => version.refetch()} />;
  }

  const attributes = version.data.data.attributes;
  const editable = attributes.state === "draft";
  const dirty = JSON.stringify(values) !== JSON.stringify(attributes.capabilities);

  return (
    <div className="space-y-6">
      <PageHeader
        back={
          <BackLink to="/rulesets/$rulesetId" params={{ rulesetId }}>
            Reglamento
          </BackLink>
        }
        title={`Revisión ${attributes.revision}`}
        description={
          editable
            ? "Borrador. Edita las capacidades y valídala para avanzar."
            : attributes.state === "validated"
              ? "Validada. Publícala o devuélvela a borrador para seguir editando."
              : "Historial publicado. Esta revisión es de solo lectura."
        }
        actions={
          <Badge
            variant={
              attributes.state === "published"
                ? "default"
                : attributes.state === "validated"
                  ? "secondary"
                  : "outline"
            }
          >
            {formatState(attributes.state)}
          </Badge>
        }
      />

      {save.error ? <ErrorNotice error={save.error} /> : null}
      {action.error ? <ErrorNotice error={action.error} /> : null}

      <section className="space-y-3">
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <h2 className="text-sm font-medium">Capacidades</h2>
          <p className="text-muted-foreground text-xs tabular-nums">Versión {attributes.version}</p>
        </div>

        <CapabilityEditor
          catalog={catalog.data?.data ?? []}
          value={values}
          onChange={setValues}
          disabled={!editable}
          loading={catalog.isPending}
        />

        {editable ? (
          <div className="flex items-center gap-3">
            <Button disabled={save.isPending || !dirty} onClick={() => save.mutate()}>
              {save.isPending ? <Spinner /> : null}
              Guardar capacidades
            </Button>
            <span className="text-muted-foreground text-sm" aria-live="polite">
              {dirty ? "Cambios sin guardar" : "Guardado"}
            </span>
          </div>
        ) : (
          <p className="text-muted-foreground text-sm">Esta revisión ya no se puede modificar.</p>
        )}
      </section>

      <section className="space-y-3">
        <h2 className="text-sm font-medium">Ciclo de vida</h2>
        <div className="flex flex-wrap gap-2">
          {attributes.state === "draft" ? (
            <Button
              disabled={action.isPending}
              onClick={() => action.mutate(() => rulesetVersions.validate(versionId))}
            >
              {action.isPending ? <Spinner /> : null}
              Validar
            </Button>
          ) : null}

          {attributes.state === "validated" ? (
            <>
              <Button
                disabled={action.isPending}
                onClick={() => action.mutate(() => rulesetVersions.publish(versionId))}
              >
                {action.isPending ? <Spinner /> : null}
                Publicar
              </Button>
              <Button
                variant="outline"
                disabled={action.isPending}
                onClick={() => action.mutate(() => rulesetVersions.returnToDraft(versionId))}
              >
                Volver a borrador
              </Button>
            </>
          ) : null}

          {attributes.state === "published" ? (
            <Button
              variant="destructive"
              disabled={action.isPending}
              onClick={() => setSuperseding(true)}
            >
              Sustituir
            </Button>
          ) : null}
        </div>
        <p className="text-muted-foreground text-xs">
          Validar comprueba el borrador. Publicar lo convierte en la revisión activa. Sustituir
          retira una revisión publicada.
        </p>
      </section>

      <section className="space-y-3">
        <h2 className="text-sm font-medium">Historial</h2>

        <ListToolbar
          state={transitionState}
          busy={transitions.isFetching}
          sortOptions={[
            { value: "-created_at", label: "Más recientes" },
            { value: "created_at", label: "Más antiguos" },
          ]}
        />

        {transitions.error ? (
          <ErrorNotice error={transitions.error} onRetry={() => transitions.refetch()} />
        ) : null}
        {transitions.isPending ? <TableSkeleton rows={3} /> : null}

        {transitions.data ? (
          <DataTable<RulesetTransitionAttributes & { id: string }>
            rows={transitions.data.data.map((item) => ({
              ...item.attributes,
              id: item.id,
            }))}
            getKey={(row) => row.id}
            empty="Todavía no hay transiciones."
            emptyHint="Validar, publicar y sustituir quedan registrados aquí."
            columns={[
              {
                header: "Evento",
                cell: (row) => <span className="font-mono text-xs">{formatEvent(row.event)}</span>,
                className: "w-auto sm:w-40",
              },
              {
                header: "Estado",
                cell: (row) => (
                  <span className="text-muted-foreground text-sm">
                    {formatState(row.from_state)} → {formatState(row.to_state)}
                  </span>
                ),
              },
              {
                header: "Actor",
                cell: (row) => (
                  <Hint label={row.actor} className="block max-w-xs truncate font-mono text-xs">
                    {row.actor === "system" ? "sistema" : row.actor}
                  </Hint>
                ),
                className: "hidden sm:table-cell",
              },
              {
                header: "Cuándo",
                cell: (row) => (
                  <span className="text-muted-foreground tabular-nums">
                    {formatDateTime(row.created_at)}
                  </span>
                ),
                className: "hidden w-48 md:table-cell",
              },
            ]}
          />
        ) : null}

        {transitions.data ? (
          <Pagination
            page={transitionState.page}
            last={lastPage(transitions.data)}
            total={totalOf(transitions.data)}
            onPage={transitionState.setPage}
          />
        ) : null}
      </section>

      <ConfirmDialog
        open={superseding}
        onOpenChange={setSuperseding}
        title="¿Sustituir esta revisión?"
        description="La revisión deja de ser la activa. El historial publicado sigue siendo legible."
        confirmLabel="Sustituir"
        isPending={action.isPending}
        error={action.error}
        onConfirm={() => action.mutate(() => rulesetVersions.supersede(versionId))}
      />
    </div>
  );
}
