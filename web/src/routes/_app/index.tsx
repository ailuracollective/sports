import { useQuery } from "@tanstack/react-query";
import { Link, createFileRoute } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import { ArrowRight01Icon } from "@hugeicons/core-free-icons";

import { PageHeader, isForbidden, surfaceClass } from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { Card, CardContent } from "@/components/shadcn/card";
import { Item, ItemActions, ItemContent, ItemGroup, ItemTitle } from "@/components/shadcn/item";
import { queryKeys, useMe } from "@/lib/api/queries";
import { capabilities, disciplines, permissions, roles, users } from "@/lib/api/resources";

export const Route = createFileRoute("/_app/")({
  head: () => ({ meta: [{ title: "Resumen · Sports" }] }),
  component: OverviewPage,
});

function OverviewPage() {
  const me = useMe();

  const accounts = useQuery({ queryKey: queryKeys.users, queryFn: users.list, retry: false });
  const roleList = useQuery({ queryKey: queryKeys.roles, queryFn: roles.list, retry: false });
  const permissionList = useQuery({
    queryKey: queryKeys.permissions,
    queryFn: permissions.list,
    retry: false,
  });
  const disciplineList = useQuery({
    queryKey: queryKeys.disciplines,
    queryFn: disciplines.list,
    retry: false,
  });
  const capabilityList = useQuery({
    queryKey: queryKeys.capabilities,
    queryFn: capabilities.list,
    retry: false,
  });

  const catalogs = [
    { label: "Cuentas", to: "/users" as const, query: accounts },
    { label: "Roles", to: "/roles" as const, query: roleList },
    { label: "Permisos", to: "/permissions" as const, query: permissionList },
    { label: "Disciplinas", to: "/disciplines" as const, query: disciplineList },
    { label: "Capacidades", to: "/capabilities" as const, query: capabilityList },
  ];

  return (
    <div className="space-y-8">
      <PageHeader
        title="Resumen"
        description="Tu sesión y los catálogos que esta cuenta puede leer."
      />

      <Card size="sm">
        <CardContent>
          <p className="text-muted-foreground text-xs">Sesión iniciada como</p>
          <p className="font-medium">{me.data?.data.attributes.email ?? "…"}</p>
        </CardContent>
      </Card>

      <section className="space-y-3">
        <h2 className="text-sm font-medium">Catálogo</h2>

        <ItemGroup className={`${surfaceClass} divide-y gap-0`}>
          {catalogs.map((item) => {
            const restricted = isForbidden(item.query.error);
            return (
              <Item
                key={item.label}
                render={<Link to={item.to} />}
                className="hover:bg-muted/50 rounded-none"
              >
                <ItemContent>
                  <ItemTitle>{item.label}</ItemTitle>
                </ItemContent>
                <ItemActions>
                  <span className="text-muted-foreground text-sm tabular-nums">
                    {item.query.isPending
                      ? "…"
                      : item.query.data
                        ? item.query.data.data.length
                        : "—"}
                  </span>
                  {restricted ? (
                    <Badge variant="outline">restringido</Badge>
                  ) : item.query.isError ? (
                    <Badge variant="destructive">error</Badge>
                  ) : (
                    <HugeiconsIcon
                      icon={ArrowRight01Icon}
                      strokeWidth={2}
                      className="text-muted-foreground size-4"
                      aria-hidden="true"
                    />
                  )}
                </ItemActions>
              </Item>
            );
          })}
        </ItemGroup>
      </section>
    </div>
  );
}
