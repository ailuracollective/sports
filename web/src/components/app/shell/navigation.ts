import { Building03Icon, Home01Icon, Settings01Icon, User03Icon } from "@hugeicons/core-free-icons";
import type { IconSvgElement } from "@hugeicons/react";

export type NavPath = "/" | "/institutions" | "/athletes" | "/settings";

export type NavDestination = {
  to: NavPath;
  label: string;
  // Shorter label for the phone tabs, where the full labels do not fit.
  shortLabel?: string;
  icon: IconSvgElement;
  // Extra path prefixes that belong to the same destination, such as a
  // configuration page reached from the hub. They never become Link targets.
  aliases?: string[];
};

// Four destinations and no second tier: Resumen is the workspace, Instituciones
// the organization directory, Deportistas the athlete directory and
// Configuración the hub that lists every other page. The same destinations are
// the desktop pills and the mobile bottom tabs.
export const destinations: NavDestination[] = [
  { to: "/", label: "Resumen", icon: Home01Icon },
  {
    to: "/institutions",
    label: "Instituciones",
    shortLabel: "Clubes",
    icon: Building03Icon,
    aliases: ["/teams"],
  },
  {
    to: "/athletes",
    label: "Deportistas",
    shortLabel: "Atletas",
    icon: User03Icon,
  },
  {
    to: "/settings",
    label: "Configuración",
    shortLabel: "Ajustes",
    icon: Settings01Icon,
    aliases: [
      "/disciplines",
      "/modalities",
      "/capabilities",
      "/rulesets",
      "/neighborhoods",
      "/users",
      "/roles",
      "/permissions",
    ],
  },
];

export function matchesPath(pathname: string, to: string): boolean {
  return to === "/" ? pathname === to : pathname.startsWith(to);
}

export function currentDestination(pathname: string): NavDestination | undefined {
  return destinations.find((destination) =>
    [destination.to, ...(destination.aliases ?? [])].some((to) => matchesPath(pathname, to)),
  );
}
