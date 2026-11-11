import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import { ArrowRight01Icon } from "@hugeicons/core-free-icons";

import { PageHeader, isForbidden, surfaceClass } from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { Card, CardContent } from "@/components/shadcn/card";
import { Item, ItemActions, ItemContent, ItemGroup, ItemTitle } from "@/components/shadcn/item";
import { Skeleton } from "@/components/shadcn/skeleton";
import { permissions, roles, users } from "@/features/access/api";
import { permissionKeys, roleKeys, userKeys } from "@/features/access/queries";
import { useMe } from "@/features/auth/queries";
import { capabilities } from "@/features/capabilities/api";
import { capabilityKeys } from "@/features/capabilities/queries";
import { disciplines } from "@/features/disciplines/api";
import { disciplineKeys } from "@/features/disciplines/queries";
import { totalOf } from "@/lib/api/list";

const countQuery = { page: 1, size: 10 } as const;

export function OverviewPage() {
  const me = useMe();

  const accounts = useQuery({
    queryKey: userKeys.list(countQuery),
    queryFn: () => users.list(countQuery),
    retry: false,
  });
  const roleList = useQuery({
    queryKey: roleKeys.list(countQuery),
    queryFn: () => roles.list(countQuery),
    retry: false,
  });
  const permissionList = useQuery({
    queryKey: permissionKeys.list(countQuery),
    queryFn: () => permissions.list(countQuery),
    retry: false,
  });
  const disciplineList = useQuery({
    queryKey: disciplineKeys.list(countQuery),
    queryFn: () => disciplines.list(countQuery),
    retry: false,
  });
  const capabilityList = useQuery({
    queryKey: capabilityKeys.list(countQuery),
    queryFn: () => capabilities.list(countQuery),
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
          {me.isPending ? (
            <Skeleton className="mt-1 h-4 w-48 max-w-full" />
          ) : (
            <p className="font-medium break-all">{me.data?.data.attributes.email ?? "…"}</p>
          )}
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
                  {item.query.isPending ? (
                    <Skeleton className="h-4 w-6" />
                  ) : (
                    <span className="text-muted-foreground text-sm tabular-nums">
                      {item.query.data ? (totalOf(item.query.data) ?? "—") : "—"}
                    </span>
                  )}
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
