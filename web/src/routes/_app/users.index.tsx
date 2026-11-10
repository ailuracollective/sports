import { useQuery } from "@tanstack/react-query";
import { Link, createFileRoute } from "@tanstack/react-router";

import { DataTable } from "@/components/app/data-table";
import { ErrorNotice, Loading, PageHeader } from "@/components/app/page";
import { queryKeys } from "@/lib/api/queries";
import type { UserAttributes } from "@/lib/api/resources";
import { users } from "@/lib/api/resources";

export const Route = createFileRoute("/_app/users/")({ component: UsersPage });

function UsersPage() {
  const list = useQuery({ queryKey: queryKeys.users, queryFn: users.list });

  return (
    <div className="space-y-4">
      <PageHeader title="Accounts" description="Every account in the API, oldest first." />

      {list.isPending ? <Loading /> : null}
      {list.error ? <ErrorNotice error={list.error} /> : null}
      {list.data ? (
        <DataTable<UserAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
          empty="No accounts yet."
          columns={[
            {
              header: "Name",
              cell: (row) => (
                <Link
                  to="/users/$userId"
                  params={{ userId: row.id }}
                  className="font-medium underline-offset-4 hover:underline"
                >
                  {row.name}
                </Link>
              ),
            },
            { header: "Email", cell: (row) => row.email },
            {
              header: "Created",
              cell: (row) => new Date(row.created_at).toLocaleDateString(),
              className: "text-muted-foreground",
            },
          ]}
        />
      ) : null}
    </div>
  );
}
