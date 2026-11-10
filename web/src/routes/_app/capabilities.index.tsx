import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { DataTable } from "@/components/app/data-table";
import { ErrorNotice, Loading, PageHeader } from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { queryKeys } from "@/lib/api/queries";
import type { CapabilityAttributes } from "@/lib/api/resources";
import { capabilities } from "@/lib/api/resources";

export const Route = createFileRoute("/_app/capabilities/")({
  component: CapabilitiesPage,
});

function CapabilitiesPage() {
  const list = useQuery({
    queryKey: queryKeys.capabilities,
    queryFn: capabilities.list,
  });

  return (
    <div className="space-y-4">
      <PageHeader
        title="Capabilities"
        description="Code-owned definitions that ruleset revisions can set. Read-only."
      />

      {list.isPending ? <Loading /> : null}
      {list.error ? <ErrorNotice error={list.error} /> : null}

      {list.data ? (
        <DataTable<CapabilityAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
          empty="No capabilities registered."
          columns={[
            {
              header: "Code",
              cell: (row) => <span className="font-mono text-xs">{row.id}</span>,
            },
            { header: "Name", cell: (row) => row.name },
            {
              header: "Version",
              cell: (row) => <Badge variant="secondary">v{row.version}</Badge>,
            },
            {
              header: "Parameters",
              cell: (row) =>
                row.parameters.length === 0
                  ? "—"
                  : row.parameters
                      .map(
                        (parameter) =>
                          `${parameter.name}: ${parameter.type}${parameter.required ? " *" : ""}`,
                      )
                      .join(", "),
              className: "text-muted-foreground text-xs",
            },
          ]}
        />
      ) : null}
    </div>
  );
}
