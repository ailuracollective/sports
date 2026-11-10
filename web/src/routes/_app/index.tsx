import { useQuery } from "@tanstack/react-query";
import { Link, createFileRoute } from "@tanstack/react-router";

import { PageHeader, isForbidden } from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/shadcn/card";
import { queryKeys, useHealth, useMe } from "@/lib/api/queries";
import { permissions, roles, users } from "@/lib/api/resources";

export const Route = createFileRoute("/_app/")({ component: OverviewPage });

function useCounts() {
  return {
    users: useQuery({
      queryKey: queryKeys.users,
      queryFn: users.list,
      retry: false,
    }),
    roles: useQuery({
      queryKey: queryKeys.roles,
      queryFn: roles.list,
      retry: false,
    }),
    permissions: useQuery({
      queryKey: queryKeys.permissions,
      queryFn: permissions.list,
      retry: false,
    }),
  };
}

function OverviewPage() {
  const me = useMe();
  const health = useHealth();
  const counts = useCounts();

  const restricted =
    isForbidden(counts.users.error) ||
    isForbidden(counts.roles.error) ||
    isForbidden(counts.permissions.error);

  return (
    <div className="space-y-6">
      <PageHeader
        title="Overview"
        description="Session, API health and the catalog sizes you can read."
      />

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardHeader>
            <CardTitle className="text-sm">API</CardTitle>
          </CardHeader>
          <CardContent>
            {health.isPending ? (
              <Badge variant="secondary">checking</Badge>
            ) : health.isError ? (
              <Badge variant="destructive">unreachable</Badge>
            ) : (
              <Badge>{health.data.data.attributes.status}</Badge>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-sm">Signed in as</CardTitle>
          </CardHeader>
          <CardContent className="truncate text-sm">
            {me.data?.data.attributes.email ?? "…"}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-sm">Accounts</CardTitle>
          </CardHeader>
          <CardContent className="text-2xl font-semibold">
            {counts.users.data?.data.length ?? (restricted ? "—" : "…")}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-sm">Roles / permissions</CardTitle>
          </CardHeader>
          <CardContent className="text-2xl font-semibold">
            {counts.roles.data?.data.length ?? (restricted ? "—" : "…")}
            <span className="text-muted-foreground"> / </span>
            {counts.permissions.data?.data.length ?? (restricted ? "—" : "…")}
          </CardContent>
        </Card>
      </div>

      {restricted ? (
        <p className="text-muted-foreground text-sm">
          Your account cannot read the administration catalogs.{" "}
          <Link to="/account" className="underline">
            Account settings
          </Link>
        </p>
      ) : null}

      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        <CatalogLink
          to="/disciplines"
          title="Disciplines"
          body="Catalog, modalities and capabilities."
        />
        <CatalogLink
          to="/users"
          title="Accounts"
          body="Roles and direct permissions per account."
        />
        <CatalogLink
          to="/rulesets/new"
          title="Rulesets"
          body="Create a ruleset and manage its revisions."
        />
      </div>
    </div>
  );
}

function CatalogLink({
  to,
  title,
  body,
}: {
  to: "/disciplines" | "/users" | "/rulesets/new";
  title: string;
  body: string;
}) {
  return (
    <Link to={to} className="hover:bg-muted/50 rounded-2xl border p-4 transition-colors">
      <span className="block text-sm font-medium">{title}</span>
      <span className="text-muted-foreground block text-sm">{body}</span>
    </Link>
  );
}
