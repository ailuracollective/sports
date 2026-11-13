import { Link } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import {
  Analytics01Icon,
  ArrowRight01Icon,
  Book02Icon,
  Building03Icon,
  Calendar01Icon,
  Folder01Icon,
  Home09Icon,
  Key01Icon,
  LockIcon,
  ServerStack01Icon,
  UserGroupIcon,
} from "@hugeicons/core-free-icons";

import { PageHeader, surfaceClass } from "@/components/app/page";

const groups = [
  {
    label: "Competición y organización",
    description: "Lo que define quién compite, dónde y cuándo.",
    entries: [
      {
        to: "/seasons",
        title: "Temporadas",
        description: "El periodo, la fecha de referencia de edad y los campeonatos que agrupa.",
        icon: Calendar01Icon,
      },
      {
        to: "/institutions",
        title: "Instituciones",
        description: "Clubes, ligas y escuelas afiliadas, con sus equipos y su barrio.",
        icon: Building03Icon,
      },
      {
        to: "/neighborhoods",
        title: "Barrios",
        description: "El territorio al que pertenece cada institución.",
        icon: Home09Icon,
      },
    ],
  },
  {
    label: "Catálogo deportivo",
    description: "Lo que un reglamento puede declarar y cómo se valida.",
    entries: [
      {
        to: "/disciplines",
        title: "Disciplinas y modalidades",
        description: "El catálogo base; los códigos son inmutables.",
        icon: Folder01Icon,
      },
      {
        to: "/capabilities",
        title: "Capacidades",
        description: "Las definiciones que cada revisión de reglamento declara.",
        icon: Analytics01Icon,
      },
      {
        to: "/rulesets",
        title: "Reglamentos",
        description: "Revisiones inmutables con su ciclo de validación y publicación.",
        icon: Book02Icon,
      },
    ],
  },
  {
    label: "Acceso y sistema",
    description: "Quién puede hacer qué, y si el servicio responde.",
    entries: [
      {
        to: "/users",
        title: "Cuentas",
        description: "Las personas que entran, sus roles y sus permisos directos.",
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
        description: "Las acciones con nombre que el sistema comprueba en cada operación.",
        icon: Key01Icon,
      },
      {
        to: "/settings/api",
        title: "Estado de la API",
        description: "Disponibilidad, dirección y referencia para integradores.",
        icon: ServerStack01Icon,
      },
    ],
  },
] as const;

export function SettingsPage() {
  return (
    <div className="space-y-6">
      <PageHeader
        title="Registro"
        meta="HUB"
        description="El resto del sistema, ordenado por lo que cambia. El trabajo diario vive en Campeonatos, Equipos y Jugadores; aquí se sostiene."
      />

      {groups.map((group, groupIndex) => (
        <section key={group.label} className="space-y-2">
          <div className="flex flex-wrap items-baseline justify-between gap-2">
            <h2 className="page-title text-xl">{group.label}</h2>
            <p className="text-muted-foreground text-[11px]">{group.description}</p>
          </div>

          <div className={`${surfaceClass} divide-y`}>
            {group.entries.map((entry, index) => (
              <Link
                key={entry.to}
                to={entry.to}
                className="group hover:bg-muted/40 grid grid-cols-[28px_28px_1fr_16px] items-center gap-3 px-4 py-3 transition-colors"
              >
                <span className="text-muted-foreground font-mono text-[10px] tracking-[0.04em]">
                  {String(groupIndex * 3 + index + 1).padStart(2, "0")}
                </span>
                <span className="border-border bg-muted/40 grid size-7 place-items-center border">
                  <HugeiconsIcon
                    icon={entry.icon}
                    strokeWidth={2}
                    className="text-muted-foreground size-4"
                    aria-hidden="true"
                  />
                </span>
                <span className="min-w-0">
                  <span className="block text-[13px] font-semibold">{entry.title}</span>
                  <span className="text-muted-foreground block text-[11px] text-pretty">
                    {entry.description}
                  </span>
                </span>
                <HugeiconsIcon
                  icon={ArrowRight01Icon}
                  strokeWidth={2}
                  className="text-muted-foreground group-hover:text-foreground size-4"
                  aria-hidden="true"
                />
              </Link>
            ))}
          </div>
        </section>
      ))}

      <footer className="text-muted-foreground flex flex-wrap justify-between gap-3 border-t pt-3 text-[10px]">
        <span>Configuración no es el trabajo diario: es el lugar donde se sostiene.</span>
        <span className="font-mono">REGISTRO · HUB</span>
      </footer>
    </div>
  );
}
