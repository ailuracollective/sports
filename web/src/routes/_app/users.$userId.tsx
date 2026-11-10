import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, createFileRoute } from "@tanstack/react-router";

import { PermissionChecklist } from "@/components/app/permission-checklist";
import { ErrorNotice, Loading, PageHeader } from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/shadcn/card";
import { queryKeys } from "@/lib/api/queries";
import { permissions, roles, users } from "@/lib/api/resources";

export const Route = createFileRoute("/_app/users/$userId")({
  component: UserDetailPage,
});

function UserDetailPage() {
  const { userId } = Route.useParams();
  const queryClient = useQueryClient();

  const user = useQuery({
    queryKey: queryKeys.user(userId),
    queryFn: () => users.get(userId),
  });
  const allRoles = useQuery({ queryKey: queryKeys.roles, queryFn: roles.list });
  const allPermissions = useQuery({
    queryKey: queryKeys.permissions,
    queryFn: permissions.list,
  });
  const assignedRoles = useQuery({
    queryKey: queryKeys.userRoles(userId),
    queryFn: () => users.roles(userId),
  });
  const assignedPermissions = useQuery({
    queryKey: queryKeys.userPermissions(userId),
    queryFn: () => users.permissions(userId),
  });

  const syncRoles = useMutation({
    mutationFn: (ids: string[]) => users.setRoles(userId, ids),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.userRoles(userId) });
      void queryClient.invalidateQueries({
        queryKey: queryKeys.userPermissions(userId),
      });
    },
  });

  const syncPermissions = useMutation({
    mutationFn: (ids: string[]) => users.setPermissions(userId, ids),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.userPermissions(userId) }),
  });

  if (user.isPending) return <Loading />;
  if (user.error) return <ErrorNotice error={user.error} />;

  const roleIds = new Set(assignedRoles.data?.data.map((item) => item.id) ?? []);
  const permissionIds = new Set(assignedPermissions.data?.data.map((item) => item.id) ?? []);

  return (
    <div className="space-y-6">
      <PageHeader
        title={user.data.data.attributes.name}
        description={user.data.data.attributes.email}
        actions={
          <Link to="/users" className="text-muted-foreground text-sm hover:underline">
            Back to accounts
          </Link>
        }
      />

      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Roles</CardTitle>
        </CardHeader>
        <CardContent className="space-y-2">
          {syncRoles.error ? <ErrorNotice error={syncRoles.error} /> : null}
          <PermissionChecklist
            items={allRoles.data?.data ?? []}
            selected={roleIds}
            disabled={syncRoles.isPending || allRoles.isPending}
            onChange={(next) => syncRoles.mutate([...next])}
          />
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Direct permissions</CardTitle>
        </CardHeader>
        <CardContent className="space-y-2">
          {syncPermissions.error ? <ErrorNotice error={syncPermissions.error} /> : null}
          <PermissionChecklist
            items={allPermissions.data?.data ?? []}
            selected={permissionIds}
            disabled={syncPermissions.isPending || allPermissions.isPending}
            onChange={(next) => syncPermissions.mutate([...next])}
          />
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Effective permissions</CardTitle>
        </CardHeader>
        <CardContent className="flex flex-wrap gap-1.5">
          {assignedPermissions.data?.data.length ? (
            assignedPermissions.data.data.map((item) => (
              <Badge key={item.id} variant="secondary" className="font-mono text-xs">
                {item.attributes.name}
              </Badge>
            ))
          ) : (
            <p className="text-muted-foreground text-sm">No permissions yet.</p>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
