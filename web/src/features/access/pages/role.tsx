import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate, useParams } from "@tanstack/react-router";
import { useState } from "react";

import { ConfirmDialog } from "@/components/app/confirm-dialog";
import {
  NamedResourceDialog,
  type NamedResourceInput,
} from "@/components/app/named-resource-dialog";
import { BackLink, ErrorNotice, PageHeader, PageSkeleton } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { PermissionChecklist } from "../components/permission-checklist";
import { permissions, roles } from "../api";
import { permissionKeys, roleKeys } from "../queries";

export function RoleDetailPage() {
  const { roleId } = useParams({ from: "/_app/roles/$roleId" });
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [removing, setRemoving] = useState(false);

  const role = useQuery({
    queryKey: roleKeys.detail(roleId),
    queryFn: () => roles.get(roleId),
  });
  const allPermissions = useQuery({
    queryKey: permissionKeys.catalog,
    queryFn: permissions.all,
  });
  const assigned = useQuery({
    queryKey: roleKeys.permissions(roleId),
    queryFn: () => roles.allPermissions(roleId),
  });

  const update = useMutation({
    mutationFn: (values: NamedResourceInput) => roles.update(roleId, values),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: roleKeys.detail(roleId) });
      await queryClient.invalidateQueries({ queryKey: roleKeys.all });
      setEditing(false);
    },
  });

  const sync = useMutation({
    mutationFn: (ids: string[]) => roles.setPermissions(roleId, ids),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: roleKeys.permissions(roleId) }),
  });

  const remove = useMutation({
    mutationFn: () => roles.remove(roleId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: roleKeys.all });
      await navigate({ to: "/roles" });
    },
  });

  if (role.isPending) return <PageSkeleton />;
  if (role.error) {
    return <ErrorNotice error={role.error} onRetry={() => role.refetch()} />;
  }

  const selected = new Set(assigned.data?.data.map((item) => item.id) ?? []);

  return (
    <div className="space-y-6">
      <PageHeader
        back={<BackLink to="/roles">Roles</BackLink>}
        title={role.data.data.attributes.name}
        description={role.data.data.attributes.description || "Sin descripción."}
        actions={
          <>
            <Button variant="outline" size="sm" onClick={() => setEditing(true)}>
              Editar
            </Button>
            <Button variant="destructive" size="sm" onClick={() => setRemoving(true)}>
              Eliminar
            </Button>
          </>
        }
      />

      {sync.error ? <ErrorNotice error={sync.error} /> : null}
      {allPermissions.error ? (
        <ErrorNotice error={allPermissions.error} onRetry={() => allPermissions.refetch()} />
      ) : null}
      {assigned.error ? (
        <ErrorNotice error={assigned.error} onRetry={() => assigned.refetch()} />
      ) : null}

      <section className="space-y-3">
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <h2 className="text-sm font-medium">Permisos</h2>
          <p className="text-muted-foreground text-xs">
            Se aplican a todas las cuentas con este rol.
          </p>
        </div>
        <PermissionChecklist
          items={allPermissions.data?.data ?? []}
          selected={selected}
          disabled={sync.isPending || allPermissions.isPending || assigned.isPending}
          loading={allPermissions.isPending || assigned.isPending}
          onChange={(next) => sync.mutate([...next])}
        />
      </section>

      <NamedResourceDialog
        open={editing}
        onOpenChange={setEditing}
        title="Editar rol"
        initial={{
          name: role.data.data.attributes.name,
          description: role.data.data.attributes.description,
        }}
        submitLabel="Guardar rol"
        isPending={update.isPending}
        error={update.error}
        onSubmit={(values) => update.mutate(values)}
      />

      <ConfirmDialog
        open={removing}
        onOpenChange={setRemoving}
        title={`¿Eliminar ${role.data.data.attributes.name}?`}
        description="Las cuentas pierden los permisos que reciben mediante este rol. No se puede deshacer."
        confirmLabel="Eliminar rol"
        isPending={remove.isPending}
        error={remove.error}
        onConfirm={() => remove.mutate()}
      />
    </div>
  );
}
