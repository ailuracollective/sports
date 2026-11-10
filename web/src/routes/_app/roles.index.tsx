import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, createFileRoute } from "@tanstack/react-router";
import { useState } from "react";

import { DataTable } from "@/components/app/data-table";
import {
  NamedResourceDialog,
  type NamedResourceInput,
} from "@/components/app/named-resource-dialog";
import { ErrorNotice, Loading, PageHeader } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { queryKeys } from "@/lib/api/queries";
import type { RoleAttributes } from "@/lib/api/resources";
import { roles } from "@/lib/api/resources";

export const Route = createFileRoute("/_app/roles/")({ component: RolesPage });

function RolesPage() {
  const queryClient = useQueryClient();
  const [creating, setCreating] = useState(false);
  const list = useQuery({ queryKey: queryKeys.roles, queryFn: roles.list });

  const create = useMutation({
    mutationFn: (values: NamedResourceInput) => roles.create(values),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.roles });
      setCreating(false);
    },
  });

  const remove = useMutation({
    mutationFn: (id: string) => roles.remove(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.roles }),
  });

  return (
    <div className="space-y-4">
      <PageHeader
        title="Roles"
        description="Groups of permissions that accounts can receive."
        actions={<Button onClick={() => setCreating(true)}>New role</Button>}
      />

      {remove.error ? <ErrorNotice error={remove.error} /> : null}
      {list.isPending ? <Loading /> : null}
      {list.error ? <ErrorNotice error={list.error} /> : null}

      {list.data ? (
        <DataTable<RoleAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
          empty="No roles yet."
          columns={[
            {
              header: "Name",
              cell: (row) => (
                <Link
                  to="/roles/$roleId"
                  params={{ roleId: row.id }}
                  className="font-medium underline-offset-4 hover:underline"
                >
                  {row.name}
                </Link>
              ),
            },
            { header: "Description", cell: (row) => row.description || "—" },
            {
              header: "",
              className: "w-24 text-right",
              cell: (row) => (
                <Button
                  variant="ghost"
                  size="sm"
                  disabled={remove.isPending}
                  onClick={() => {
                    if (window.confirm(`Delete role ${row.name}?`)) {
                      remove.mutate(row.id);
                    }
                  }}
                >
                  Delete
                </Button>
              ),
            },
          ]}
        />
      ) : null}

      <NamedResourceDialog
        open={creating}
        onOpenChange={setCreating}
        title="New role"
        description="The name must be unique."
        submitLabel="Create role"
        isPending={create.isPending}
        error={create.error}
        onSubmit={(values) => create.mutate(values)}
      />
    </div>
  );
}
