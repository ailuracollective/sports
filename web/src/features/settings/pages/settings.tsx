import { Link } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import {
  Analytics01Icon,
  ArrowRight01Icon,
  Book02Icon,
  Calendar01Icon,
  Folder01Icon,
  Home09Icon,
  Key01Icon,
  LockIcon,
  ServerStack01Icon,
  UserGroupIcon,
} from "@hugeicons/core-free-icons";

import { PageHeader, surfaceClass } from "@/components/app/page";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemTitle,
} from "@/components/shadcn/item";

const groups = [
  {
    label: "Gestión de usuarios",
    entries: [
      {
        to: "/users",
        title: "Cuentas",
        description: "Las personas que pueden entrar, sus roles y sus permisos directos.",
        icon: UserGroupIcon,
      },
      {
        to: "/roles",
        title: "Roles",
        description: "Agrupaciones de permisos que se asignan a las cuentas.",
        icon: LockIcon,
      },
      {
        to: "/permissions",
        title: "Permisos",
        description: "Las acciones con nombre que la API comprueba en cada petición.",
        icon: Key01Icon,
      },
    ],
  },
  {
    label: "Organización",
    entries: [
      {
        to: "/neighborhoods",
        title: "Barrios",
        description: "Las zonas a las que pertenecen las instituciones; siempre están disponibles.",
        icon: Home09Icon,
      },
      {
        to: "/seasons",
        title: "Temporadas",
        description: "Temporadas, campeonatos y competiciones con su configuración deportiva.",
        icon: Calendar01Icon,
      },
    ],
  },
  {
    label: "Catálogo",
    entries: [
      {
        to: "/disciplines",
        title: "Disciplinas",
        description: "Las disciplinas y sus modalidades; el código es inmutable.",
        icon: Folder01Icon,
      },
      {
        to: "/capabilities",
        title: "Capacidades",
        description: "Las definiciones del código que cada revisión de reglamento declara.",
        icon: Analytics01Icon,
      },
      {
        to: "/rulesets",
        title: "Reglamentos",
        description: "Cada reglamento con sus versiones y su ciclo de publicación.",
        icon: Book02Icon,
      },
    ],
  },
  {
    label: "Sistema",
    entries: [
      {
        to: "/settings/api",
        title: "API",
        description: "Su estado, su dirección y la referencia que leen los integradores.",
        icon: ServerStack01Icon,
      },
    ],
  },
] as const;

export function SettingsPage() {
  return (
    <div className="space-y-8">
      <PageHeader
        title="Configuración"
        description="Empieza por Organización (barrios e instituciones) y Temporadas; luego el Catálogo (disciplinas, modalidades, reglamentos). Cada entrada explica qué hace."
      />

      {groups.map((group) => (
        <section key={group.label} className="space-y-3">
          <h2 className="text-sm font-medium">{group.label}</h2>

          <ItemGroup className={`${surfaceClass} divide-y gap-0`}>
            {group.entries.map((entry) => (
              <Item
                key={entry.to}
                render={<Link to={entry.to} />}
                className="hover:bg-muted/50 rounded-none"
              >
                <ItemContent>
                  <ItemTitle className="flex items-center gap-2">
                    <HugeiconsIcon
                      icon={entry.icon}
                      strokeWidth={2}
                      className="text-muted-foreground size-4"
                      aria-hidden="true"
                    />
                    {entry.title}
                  </ItemTitle>
                  <ItemDescription>{entry.description}</ItemDescription>
                </ItemContent>
                <ItemActions>
                  <HugeiconsIcon
                    icon={ArrowRight01Icon}
                    strokeWidth={2}
                    className="text-muted-foreground size-4"
                    aria-hidden="true"
                  />
                </ItemActions>
              </Item>
            ))}
          </ItemGroup>
        </section>
      ))}
    </div>
  );
}
