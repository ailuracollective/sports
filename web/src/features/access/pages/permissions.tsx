import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { HugeiconsIcon } from "@hugeicons/react";
import { Delete02Icon, Edit02Icon, MoreHorizontalCircle01Icon } from "@hugeicons/core-free-icons";
import { useState } from "react";

import { ConfirmDialog } from "@/components/app/confirm-dialog";
import { DataTable } from "@/components/app/data-table";
import { Hint } from "@/components/app/hint";
import { ListToolbar, Pagination, useListState } from "@/components/app/list-controls";
import {
  NamedResourceDialog,
  type NamedResourceInput,
} from "@/components/app/named-resource-dialog";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/shadcn/dropdown-menu";
import { lastPage, totalOf } from "@/lib/api/list";
import { formatDate } from "@/lib/format";
import { AccessTabs } from "../components/access-tabs";
import { permissions, type PermissionAttributes } from "../api";
import { permissionKeys } from "../queries";

export function PermissionsPage() {
  const queryClient = useQueryClient();
  const [creating, setCreating] = useState(false);
  const [editing, setEditing] = useState<
    { id: string; name: string; description: string } | undefined
  >(undefined);
  const [removing, setRemoving] = useState<{ id: string; name: string } | undefined>();
  const state = useListState({ sort: "name" });

  const list = useQuery({
    queryKey: permissionKeys.list(state.query),
    queryFn: () => permissions.list(state.query),
    placeholderData: keepPreviousData,
  });

  const invalidate = () => queryClient.invalidateQueries({ queryKey: permissionKeys.all });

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
    onSuccess: async () => {
      await invalidate();
      setRemoving(undefined);
    },
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Gestión de usuarios"
        description="Las cuentas, los roles y los permisos que gobiernan el acceso a la API."
        actions={<Button onClick={() => setCreating(true)}>Nuevo permiso</Button>}
      />

      <AccessTabs active="permissions" />

      <ListToolbar
        state={state}
        busy={list.isFetching}
        filters={[{ field: "name", label: "Nombre" }]}
        sortOptions={[
          { value: "name", label: "Nombre" },
          { value: "-created_at", label: "Más recientes" },
        ]}
      />

      {list.error ? <ErrorNotice error={list.error} onRetry={() => list.refetch()} /> : null}
      {list.isPending ? <TableSkeleton /> : null}

      {list.data ? (
        <DataTable<PermissionAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
          filtered={state.hasFilters}
          onClear={state.clearFilters}
          empty="Todavía no hay permisos."
          emptyHint="Un permiso es el nombre que comprueba una ruta. Los roles los agrupan."
          emptyAction={
            <Button size="sm" onClick={() => setCreating(true)}>
              Nuevo permiso
            </Button>
          }
          columns={[
            {
              header: "Nombre",
              cell: (row) => (
                <Hint label={row.name} className="block max-w-md truncate font-mono text-xs">
                  {row.name}
                </Hint>
              ),
            },
            {
              header: "Descripción",
              cell: (row) => (
                <Hint
                  label={row.description || undefined}
                  className="text-muted-foreground block max-w-md truncate"
                >
                  {row.description || "—"}
                </Hint>
              ),
              className: "hidden sm:table-cell",
            },
            {
              header: "Actualizado",
              cell: (row) => (
                <span className="text-muted-foreground tabular-nums">
                  {formatDate(row.updated_at)}
                </span>
              ),
              className: "hidden w-40 md:table-cell",
            },
            {
              header: <span className="sr-only">Acciones</span>,
              className: "w-12 text-right",
              cell: (row) => (
                <DropdownMenu>
                  <DropdownMenuTrigger
                    render={
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        className="ml-auto"
                        aria-label={`Acciones de ${row.name}`}
                      />
                    }
                  >
                    <HugeiconsIcon icon={MoreHorizontalCircle01Icon} strokeWidth={2} />
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end">
                    <DropdownMenuItem
                      onClick={() =>
                        setEditing({
                          id: row.id,
                          name: row.name,
                          description: row.description,
                        })
                      }
                    >
                      <HugeiconsIcon icon={Edit02Icon} strokeWidth={2} />
                      Editar permiso
                    </DropdownMenuItem>
                    <DropdownMenuSeparator />
                    <DropdownMenuItem
                      variant="destructive"
                      onClick={() => setRemoving({ id: row.id, name: row.name })}
                    >
                      <HugeiconsIcon icon={Delete02Icon} strokeWidth={2} />
                      Eliminar permiso
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              ),
            },
          ]}
        />
      ) : null}

      {list.data ? (
        <Pagination
          page={state.page}
          last={lastPage(list.data)}
          total={totalOf(list.data)}
          onPage={state.setPage}
        />
      ) : null}

      <NamedResourceDialog
        open={creating}
        onOpenChange={setCreating}
        title="Nuevo permiso"
        description="Las rutas comparan este nombre exacto, por ejemplo users.list."
        submitLabel="Crear permiso"
        isPending={create.isPending}
        error={create.error}
        onSubmit={(values) => create.mutate(values)}
      />

      <NamedResourceDialog
        open={editing !== undefined}
        onOpenChange={(open) => {
          if (!open) setEditing(undefined);
        }}
        title="Editar permiso"
        initial={editing}
        submitLabel="Guardar permiso"
        isPending={update.isPending}
        error={update.error}
        onSubmit={(values) => update.mutate(values)}
      />

      <ConfirmDialog
        open={removing !== undefined}
        onOpenChange={(open) => {
          if (!open) setRemoving(undefined);
        }}
        title={`¿Eliminar ${removing?.name ?? "el permiso"}?`}
        description="Los roles y las cuentas pierden este permiso. Las rutas seguirán comprobando el nombre y denegarán el acceso."
        confirmLabel="Eliminar permiso"
        isPending={remove.isPending}
        error={remove.error}
        onConfirm={() => removing && remove.mutate(removing.id)}
      />
    </div>
  );
}
