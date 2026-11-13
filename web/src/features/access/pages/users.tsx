import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { DataTable } from "@/components/app/data-table";
import { Hint } from "@/components/app/hint";
import { ListToolbar, Pagination, useListSearch } from "@/components/app/list-controls";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
import { lastPage, totalOf } from "@/lib/api/list";
import { formatDate } from "@/lib/format";
import { users, type UserAttributes } from "../api";
import { userKeys } from "../queries";
import { AccessTabs } from "../components/access-tabs";

export function UsersPage() {
  const state = useListSearch({ sort: "-created_at", filterFields: { email: "email" } });
  const list = useQuery({
    queryKey: userKeys.list(state.query),
    queryFn: () => users.list(state.query),
    placeholderData: keepPreviousData,
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Gestión de usuarios"
        description="Las cuentas, los roles y los permisos que gobiernan el acceso a la API."
      />

      <AccessTabs active="users" />

      <ListToolbar
        state={state}
        busy={list.isFetching}
        filters={[
          { field: "name", label: "Nombre" },
          { field: "email", label: "Correo" },
        ]}
        sortOptions={[
          { value: "-created_at", label: "Más recientes" },
          { value: "name", label: "Nombre" },
          { value: "email", label: "Correo" },
        ]}
      />

      {list.error ? <ErrorNotice error={list.error} onRetry={() => list.refetch()} /> : null}
      {list.isPending ? <TableSkeleton /> : null}

      {list.data ? (
        <DataTable<UserAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
          filtered={state.hasFilters}
          onClear={state.clearFilters}
          empty="Todavía no hay cuentas."
          emptyHint="Las cuentas aparecen aquí cuando las personas se registran."
          columns={[
            {
              header: "Nombre",
              cell: (row) => (
                <Link
                  to="/users/$userId"
                  params={{ userId: row.id }}
                  className="inline-block max-w-md font-medium underline-offset-4 hover:underline"
                >
                  <Hint label={row.name} className="block truncate">
                    {row.name}
                  </Hint>
                </Link>
              ),
            },
            {
              header: "Correo",
              cell: (row) => (
                <Hint label={row.email} className="text-muted-foreground block max-w-xs truncate">
                  {row.email}
                </Hint>
              ),
            },
            {
              header: "Creada",
              cell: (row) => (
                <span className="text-muted-foreground tabular-nums">
                  {formatDate(row.created_at)}
                </span>
              ),
              className: "hidden w-40 sm:table-cell",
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
    </div>
  );
}
