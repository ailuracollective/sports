import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { PermissionChecklist } from "@/components/app/permission-checklist";
import { BackLink, ErrorNotice, PageHeader, PageSkeleton } from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { Spinner } from "@/components/shadcn/spinner";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/shadcn/tabs";
import { queryKeys } from "@/lib/api/queries";
import { permissions, roles, users } from "@/lib/api/resources";

export const Route = createFileRoute("/_app/users/$userId")({
  head: () => ({ meta: [{ title: "Cuenta · Sports" }] }),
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

  if (user.isPending) return <PageSkeleton />;
  if (user.error) {
    return <ErrorNotice error={user.error} onRetry={() => user.refetch()} />;
  }

  const roleIds = new Set(assignedRoles.data?.data.map((item) => item.id) ?? []);
  const permissionIds = new Set(assignedPermissions.data?.data.map((item) => item.id) ?? []);
  const saving = syncRoles.isPending || syncPermissions.isPending;

  return (
    <div className="space-y-6">
      <PageHeader
        back={<BackLink to="/users">Cuentas</BackLink>}
        title={user.data.data.attributes.name}
        description={user.data.data.attributes.email}
        actions={
          <span className="text-muted-foreground inline-flex items-center gap-2 text-sm">
            {saving ? (
              <>
                <Spinner className="size-3.5" />
                Guardando
              </>
            ) : (
              "Los cambios se guardan al instante"
            )}
          </span>
        }
      />

      {syncRoles.error ? <ErrorNotice error={syncRoles.error} /> : null}
      {syncPermissions.error ? <ErrorNotice error={syncPermissions.error} /> : null}
      {allRoles.error ? (
        <ErrorNotice error={allRoles.error} onRetry={() => allRoles.refetch()} />
      ) : null}
      {allPermissions.error ? (
        <ErrorNotice error={allPermissions.error} onRetry={() => allPermissions.refetch()} />
      ) : null}
      {assignedRoles.error ? (
        <ErrorNotice error={assignedRoles.error} onRetry={() => assignedRoles.refetch()} />
      ) : null}
      {assignedPermissions.error ? (
        <ErrorNotice
          error={assignedPermissions.error}
          onRetry={() => assignedPermissions.refetch()}
        />
      ) : null}

      <Tabs defaultValue="roles" className="gap-4">
        <TabsList>
          <TabsTrigger value="roles">
            Roles
            <span className="text-muted-foreground text-xs tabular-nums">{roleIds.size}</span>
          </TabsTrigger>
          <TabsTrigger value="permissions">
            Permisos directos
            <span className="text-muted-foreground text-xs tabular-nums">{permissionIds.size}</span>
          </TabsTrigger>
          <TabsTrigger value="effective">
            Efectivos
            <span className="text-muted-foreground text-xs tabular-nums">
              {assignedPermissions.data?.data.length ?? 0}
            </span>
          </TabsTrigger>
        </TabsList>

        <TabsContent value="roles">
          <PermissionChecklist
            items={allRoles.data?.data ?? []}
            selected={roleIds}
            disabled={syncRoles.isPending || allRoles.isPending || assignedRoles.isPending}
            onChange={(next) => syncRoles.mutate([...next])}
          />
        </TabsContent>

        <TabsContent value="permissions">
          <PermissionChecklist
            items={allPermissions.data?.data ?? []}
            selected={permissionIds}
            disabled={
              syncPermissions.isPending || allPermissions.isPending || assignedPermissions.isPending
            }
            onChange={(next) => syncPermissions.mutate([...next])}
          />
        </TabsContent>

        <TabsContent value="effective">
          <div className="flex flex-wrap gap-1.5">
            {assignedPermissions.data?.data.length ? (
              assignedPermissions.data.data.map((item) => (
                <Badge key={item.id} variant="secondary" className="font-mono text-xs">
                  {item.attributes.name}
                </Badge>
              ))
            ) : (
              <p className="text-muted-foreground text-sm">
                Esta cuenta no tiene permisos, ni directamente ni mediante un rol.
              </p>
            )}
          </div>
        </TabsContent>
      </Tabs>
    </div>
  );
}
