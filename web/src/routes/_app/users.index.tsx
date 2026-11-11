import { useQuery } from "@tanstack/react-query";
import { Link, createFileRoute } from "@tanstack/react-router";

import { DataTable } from "@/components/app/data-table";
import { Hint } from "@/components/app/hint";
import { AccessTabs } from "@/components/app/access-tabs";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
import { queryKeys } from "@/lib/api/queries";
import type { UserAttributes } from "@/lib/api/resources";
import { users } from "@/lib/api/resources";
import { formatDate } from "@/lib/format";

export const Route = createFileRoute("/_app/users/")({
  head: () => ({ meta: [{ title: "Cuentas · Sports" }] }),
  component: UsersPage,
});

function UsersPage() {
  const list = useQuery({ queryKey: queryKeys.users, queryFn: users.list });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Gestión de usuarios"
        description="Las cuentas, los roles y los permisos que gobiernan el acceso a la API."
      />

      <AccessTabs active="users" />

      {list.error ? <ErrorNotice error={list.error} onRetry={() => list.refetch()} /> : null}
      {list.isPending ? <TableSkeleton /> : null}

      {list.data ? (
        <DataTable<UserAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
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
              className: "w-40",
            },
          ]}
        />
      ) : null}
    </div>
  );
}
