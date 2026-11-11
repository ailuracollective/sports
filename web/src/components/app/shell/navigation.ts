export type NavPath = "/" | "/settings";

export type NavDestination = {
  to: NavPath;
  label: string;
  // Extra path prefixes that belong to the same destination, such as a
  // configuration page reached from the hub. They never become Link targets.
  aliases?: string[];
};

// Two destinations and no second tier: Resumen is the workspace, Configuración
// is the hub that lists every other page.
export const destinations: NavDestination[] = [
  { to: "/", label: "Resumen" },
  {
    to: "/settings",
    label: "Configuración",
    aliases: [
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
