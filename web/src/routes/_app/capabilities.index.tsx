import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { DataTable } from "@/components/app/data-table";
import { Hint } from "@/components/app/hint";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { queryKeys } from "@/lib/api/queries";
import type { CapabilityAttributes } from "@/lib/api/resources";
import { capabilities } from "@/lib/api/resources";
import { formatParameterType } from "@/lib/format";

export const Route = createFileRoute("/_app/capabilities/")({
  head: () => ({ meta: [{ title: "Capacidades · Sports" }] }),
  component: CapabilitiesPage,
});

function CapabilitiesPage() {
  const list = useQuery({
    queryKey: queryKeys.capabilities,
    queryFn: capabilities.list,
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Capacidades"
        description="Definiciones que pertenecen al código de la API. Las revisiones de reglamentos eligen de este catálogo; aquí no se puede editar nada."
      />

      {list.error ? <ErrorNotice error={list.error} onRetry={() => list.refetch()} /> : null}
      {list.isPending ? <TableSkeleton rows={4} /> : null}

      {list.data ? (
        <DataTable<CapabilityAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
          empty="No hay capacidades registradas."
          emptyHint="Las capacidades se definen en el código de la API, no en esta aplicación."
          columns={[
            {
              header: "Código",
              cell: (row) => (
                <Hint label={row.id} className="block max-w-xs truncate font-mono text-xs">
                  {row.id}
                </Hint>
              ),
            },
            {
              header: "Nombre",
              cell: (row) => (
                <div className="max-w-md">
                  <Hint label={row.name} className="block truncate">
                    {row.name}
                  </Hint>
                  {row.description ? (
                    <Hint
                      label={row.description}
                      className="text-muted-foreground block truncate text-xs"
                    >
                      {row.description}
                    </Hint>
                  ) : null}
                </div>
              ),
            },
            {
              header: "Versión",
              cell: (row) => <Badge variant="secondary">v{row.version}</Badge>,
              className: "w-24",
            },
            {
              header: "Parámetros",
              cell: (row) =>
                row.parameters.length === 0 ? (
                  <span className="text-muted-foreground text-sm">Ninguno</span>
                ) : (
                  <div className="flex flex-wrap gap-1">
                    {row.parameters.map((parameter) => (
                      <Badge key={parameter.name} variant="outline" className="font-mono text-xs">
                        {parameter.name}: {formatParameterType(parameter.type)}
                        {parameter.required ? "*" : ""}
                      </Badge>
                    ))}
                  </div>
                ),
            },
          ]}
        />
      ) : null}
    </div>
  );
}
