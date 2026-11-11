import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import { Delete02Icon, MoreHorizontalCircle01Icon } from "@hugeicons/core-free-icons";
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
  DropdownMenuTrigger,
} from "@/components/shadcn/dropdown-menu";
import { lastPage, totalOf } from "@/lib/api/list";
import { AccessTabs } from "../components/access-tabs";
import { roles, type RoleAttributes } from "../api";
import { roleKeys } from "../queries";

export function RolesPage() {
  const queryClient = useQueryClient();
  const [creating, setCreating] = useState(false);
  const [removing, setRemoving] = useState<{ id: string; name: string } | undefined>();
  const state = useListState({ sort: "name" });
  const list = useQuery({
    queryKey: roleKeys.list(state.query),
    queryFn: () => roles.list(state.query),
    placeholderData: keepPreviousData,
  });

  const create = useMutation({
    mutationFn: (values: NamedResourceInput) => roles.create(values),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: roleKeys.all });
      setCreating(false);
    },
  });

  const remove = useMutation({
    mutationFn: (id: string) => roles.remove(id),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: roleKeys.all });
      setRemoving(undefined);
    },
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Gestión de usuarios"
        description="Las cuentas, los roles y los permisos que gobiernan el acceso a la API."
        actions={<Button onClick={() => setCreating(true)}>Nuevo rol</Button>}
      />

      <AccessTabs active="roles" />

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
        <DataTable<RoleAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
          filtered={state.hasFilters}
          onClear={state.clearFilters}
          empty="Todavía no hay roles."
          emptyHint="Los roles agrupan permisos para concederlos de una vez."
          emptyAction={
            <Button size="sm" onClick={() => setCreating(true)}>
              Nuevo rol
            </Button>
          }
          columns={[
            {
              header: "Nombre",
              cell: (row) => (
                <Link
                  to="/roles/$roleId"
                  params={{ roleId: row.id }}
                  className="inline-block max-w-md font-medium underline-offset-4 hover:underline"
                >
                  <Hint label={row.name} className="block truncate">
                    {row.name}
                  </Hint>
                </Link>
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
                      variant="destructive"
                      onClick={() => setRemoving({ id: row.id, name: row.name })}
                    >
                      <HugeiconsIcon icon={Delete02Icon} strokeWidth={2} />
                      Eliminar rol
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
        title="Nuevo rol"
        description="La convención es usar nombres en minúsculas; el nombre debe ser único."
        submitLabel="Crear rol"
        isPending={create.isPending}
        error={create.error}
        onSubmit={(values) => create.mutate(values)}
      />

      <ConfirmDialog
        open={removing !== undefined}
        onOpenChange={(open) => {
          if (!open) setRemoving(undefined);
        }}
        title={`¿Eliminar ${removing?.name ?? "el rol"}?`}
        description="Las cuentas pierden los permisos que reciben mediante este rol. No se puede deshacer."
        confirmLabel="Eliminar rol"
        isPending={remove.isPending}
        error={remove.error}
        onConfirm={() => removing && remove.mutate(removing.id)}
      />
    </div>
  );
}
