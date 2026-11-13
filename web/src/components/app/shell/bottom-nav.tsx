import { Link, useRouterState } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";

import { currentDestination, destinations } from "./navigation";

/**
 * The phone shell's primary navigation: five thumb-reachable tabs on the
 * bottom edge. It is a row of the shell, not an overlay, so the content scroll
 * ends above it and no scrollbar runs behind it. From md up the same
 * destinations live in the top bar.
 */
export function BottomNav() {
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  const active = currentDestination(pathname);

  return (
    <nav
      aria-label="Principal"
      className="bg-bar text-bar-foreground border-brand shrink-0 border-t-2 pb-[env(safe-area-inset-bottom)] md:hidden"
    >
      <div className="flex items-stretch">
        {destinations.map((destination) => {
          const current = destination === active;
          return (
            <Link
              key={destination.label}
              to={destination.to}
              aria-current={current ? "page" : undefined}
              className={
                current
                  ? "text-lane relative flex min-h-14 flex-1 flex-col items-center justify-center gap-1 text-[10px] font-semibold"
                  : "text-bar-foreground/55 hover:text-bar-foreground flex min-h-14 flex-1 flex-col items-center justify-center gap-1 text-[10px] font-medium transition-colors"
              }
            >
              <HugeiconsIcon icon={destination.icon} strokeWidth={2} className="size-[18px]" />
              {destination.shortLabel ?? destination.label}
              {current ? (
                <span aria-hidden="true" className="bg-lane absolute inset-x-4 top-0 h-0.5" />
              ) : null}
            </Link>
          );
        })}
      </div>
    </nav>
  );
}
