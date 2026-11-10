import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, createFileRoute, useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import {
  NamedResourceDialog,
  type NamedResourceInput,
} from "@/components/app/named-resource-dialog";
import { ErrorNotice, Loading, PageHeader } from "@/components/app/page";
import { PermissionChecklist } from "@/components/app/permission-checklist";
import { Button } from "@/components/shadcn/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/shadcn/card";
import { queryKeys } from "@/lib/api/queries";
import { permissions, roles } from "@/lib/api/resources";

export const Route = createFileRoute("/_app/roles/$roleId")({
  component: RoleDetailPage,
});

function RoleDetailPage() {
  const { roleId } = Route.useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);

  const role = useQuery({
    queryKey: queryKeys.role(roleId),
    queryFn: () => roles.get(roleId),
  });
  const allPermissions = useQuery({
    queryKey: queryKeys.permissions,
    queryFn: permissions.list,
  });
  const assigned = useQuery({
    queryKey: queryKeys.rolePermissions(roleId),
    queryFn: () => roles.permissions(roleId),
  });

  const update = useMutation({
    mutationFn: (values: NamedResourceInput) => roles.update(roleId, values),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.role(roleId) });
      await queryClient.invalidateQueries({ queryKey: queryKeys.roles });
      setEditing(false);
    },
  });

  const sync = useMutation({
    mutationFn: (ids: string[]) => roles.setPermissions(roleId, ids),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.rolePermissions(roleId) }),
  });

  const remove = useMutation({
    mutationFn: () => roles.remove(roleId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.roles });
      await navigate({ to: "/roles" });
    },
  });

  if (role.isPending) return <Loading />;
  if (role.error) return <ErrorNotice error={role.error} />;

  const selected = new Set(assigned.data?.data.map((item) => item.id) ?? []);

  return (
    <div className="space-y-6">
      <PageHeader
        title={role.data.data.attributes.name}
        description={role.data.data.attributes.description}
        actions={
          <>
            <Button variant="outline" size="sm" onClick={() => setEditing(true)}>
              Edit
            </Button>
            <Button
              variant="ghost"
              size="sm"
              disabled={remove.isPending}
              onClick={() => {
                if (window.confirm("Delete this role?")) remove.mutate();
              }}
            >
              Delete
            </Button>
            <Link to="/roles" className="text-muted-foreground text-sm hover:underline">
              Back
            </Link>
          </>
        }
      />

      {remove.error ? <ErrorNotice error={remove.error} /> : null}

      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Permissions</CardTitle>
        </CardHeader>
        <CardContent className="space-y-2">
          {sync.error ? <ErrorNotice error={sync.error} /> : null}
          <PermissionChecklist
            items={allPermissions.data?.data ?? []}
            selected={selected}
            disabled={sync.isPending || allPermissions.isPending}
            onChange={(next) => sync.mutate([...next])}
          />
        </CardContent>
      </Card>

      <NamedResourceDialog
        open={editing}
        onOpenChange={setEditing}
        title="Edit role"
        initial={{
          name: role.data.data.attributes.name,
          description: role.data.data.attributes.description,
        }}
        submitLabel="Save role"
        isPending={update.isPending}
        error={update.error}
        onSubmit={(values) => update.mutate(values)}
      />
    </div>
  );
}
