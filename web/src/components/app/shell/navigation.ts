import {
  Home01Icon,
  Settings01Icon,
  Shirt01Icon,
  TrophyIcon,
  UserGroupIcon,
} from "@hugeicons/core-free-icons";
import type { IconSvgElement } from "@hugeicons/react";

export type NavPath = "/" | "/championships" | "/teams" | "/athletes" | "/settings";

export type NavDestination = {
  to: NavPath;
  label: string;
  // Shorter label for the phone tabs, where the full labels do not fit.
  shortLabel?: string;
  icon: IconSvgElement;
  // Extra path prefixes that belong to the same destination. They never become
  // Link targets.
  aliases?: string[];
};

// Five destinations: the three core records and the two supporting areas. The
// same destinations are the desktop nav and the mobile bottom tabs.
export const destinations: NavDestination[] = [
  { to: "/", label: "Resumen", icon: Home01Icon },
  {
    to: "/championships",
    label: "Campeonatos",
    shortLabel: "Campeonatos",
    icon: TrophyIcon,
  },
  {
    to: "/teams",
    label: "Equipos",
    icon: Shirt01Icon,
  },
  {
    to: "/athletes",
    label: "Jugadores",
    shortLabel: "Jugadores",
    icon: UserGroupIcon,
  },
  {
    to: "/settings",
    label: "Registro",
    shortLabel: "Registro",
    icon: Settings01Icon,
    aliases: [
      "/seasons",
      "/competitions",
      "/institutions",
      "/neighborhoods",
      "/disciplines",
      "/modalities",
      "/capabilities",
      "/rulesets",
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
