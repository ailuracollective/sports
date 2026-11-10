import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useState } from "react";

import { DataTable } from "@/components/app/data-table";
import {
  NamedResourceDialog,
  type NamedResourceInput,
} from "@/components/app/named-resource-dialog";
import { ErrorNotice, Loading, PageHeader } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { queryKeys } from "@/lib/api/queries";
import type { PermissionAttributes } from "@/lib/api/resources";
import { permissions } from "@/lib/api/resources";

export const Route = createFileRoute("/_app/permissions/")({
  component: PermissionsPage,
});

function PermissionsPage() {
  const queryClient = useQueryClient();
  const [creating, setCreating] = useState(false);
  const [editing, setEditing] = useState<
    { id: string; name: string; description: string } | undefined
  >(undefined);

  const list = useQuery({ queryKey: queryKeys.permissions, queryFn: permissions.list });

  const invalidate = () => queryClient.invalidateQueries({ queryKey: queryKeys.permissions });

  const create = useMutation({
    mutationFn: (values: NamedResourceInput) => permissions.create(values),
    onSuccess: async () => {
      await invalidate();
      setCreating(false);
    },
  });

  const update = useMutation({
    mutationFn: (values: NamedResourceInput) => permissions.update(editing?.id ?? "", values),
    onSuccess: async () => {
      await invalidate();
      setEditing(undefined);
    },
  });

  const remove = useMutation({
    mutationFn: (id: string) => permissions.remove(id),
    onSuccess: invalidate,
  });

  return (
    <div className="space-y-4">
      <PageHeader
        title="Permissions"
        description="Named abilities checked by the API routes."
        actions={<Button onClick={() => setCreating(true)}>New permission</Button>}
      />

      {remove.error ? <ErrorNotice error={remove.error} /> : null}
      {list.isPending ? <Loading /> : null}
      {list.error ? <ErrorNotice error={list.error} /> : null}

      {list.data ? (
        <DataTable<PermissionAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
          empty="No permissions yet."
          columns={[
            {
              header: "Name",
              cell: (row) => <span className="font-mono text-xs">{row.name}</span>,
            },
            { header: "Description", cell: (row) => row.description || "—" },
            {
              header: "",
              className: "w-40 text-right",
              cell: (row) => (
                <div className="flex justify-end gap-1">
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() =>
                      setEditing({
                        id: row.id,
                        name: row.name,
                        description: row.description,
                      })
                    }
                  >
                    Edit
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    disabled={remove.isPending}
                    onClick={() => {
                      if (window.confirm(`Delete permission ${row.name}?`)) {
                        remove.mutate(row.id);
                      }
                    }}
                  >
                    Delete
                  </Button>
                </div>
              ),
            },
          ]}
        />
      ) : null}

      <NamedResourceDialog
        open={creating}
        onOpenChange={setCreating}
        title="New permission"
        description="Route checks compare this exact name."
        submitLabel="Create permission"
        isPending={create.isPending}
        error={create.error}
        onSubmit={(values) => create.mutate(values)}
      />

      <NamedResourceDialog
        open={editing !== undefined}
        onOpenChange={(open) => {
          if (!open) setEditing(undefined);
        }}
        title="Edit permission"
        initial={editing}
        submitLabel="Save permission"
        isPending={update.isPending}
        error={update.error}
        onSubmit={(values) => update.mutate(values)}
      />
    </div>
  );
}
