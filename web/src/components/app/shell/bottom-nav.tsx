import { Link, useRouterState } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";

import { currentDestination, destinations } from "./navigation";

/**
 * The phone shell's primary navigation: four thumb-reachable tabs on the bottom
 * edge. It is a row of the shell, not an overlay, so the content scroll ends
 * above it and no scrollbar runs behind it. From md up the same destinations
 * live in the top bar pills.
 */
export function BottomNav() {
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  const active = currentDestination(pathname);

  return (
    <nav
      aria-label="Principal"
      className="shrink-0 border-t pb-[env(safe-area-inset-bottom)] md:hidden"
    >
      <div className="flex items-stretch gap-1 px-2 py-1.5">
        {destinations.map((destination) => {
          const current = destination === active;
          return (
            <Link
              key={destination.label}
              to={destination.to}
              aria-current={current ? "page" : undefined}
              className="flex min-h-12 flex-1 items-center justify-center"
            >
              <span
                className={
                  current
                    ? "bg-primary text-primary-foreground flex h-10 items-center gap-1.5 rounded-full px-2 text-xs font-medium sm:gap-2 sm:px-4 sm:text-sm"
                    : "text-muted-foreground hover:bg-muted hover:text-foreground flex h-10 items-center gap-1.5 rounded-full px-2 text-xs font-medium transition-colors sm:gap-2 sm:px-4 sm:text-sm"
                }
              >
                <HugeiconsIcon
                  icon={destination.icon}
                  strokeWidth={2}
                  className="hidden size-5 sm:block"
                />
                {destination.shortLabel ?? destination.label}
              </span>
            </Link>
          );
        })}
      </div>
    </nav>
  );
}
