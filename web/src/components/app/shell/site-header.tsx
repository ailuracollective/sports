import { Link, useRouterState } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import { TrophyIcon } from "@hugeicons/core-free-icons";

import { ThemeToggle } from "@/components/app/theme-toggle";
import { useMe } from "@/features/auth/queries";
import { currentDestination, destinations } from "./navigation";
import { UserMenu } from "./user-menu";

export function SiteHeader() {
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  const { data: me } = useMe();
  const user = {
    name: me?.data.attributes.name ?? "Cuenta",
    email: me?.data.attributes.email ?? "",
  };
  const active = currentDestination(pathname);

  return (
    // Below md this is the phone app bar: one row, no section pills (they are
    // the bottom tabs), and the safe area above the notch is part of its height.
    <header className="border-b border-border pt-[env(safe-area-inset-top)] md:h-16 md:border-white/60 md:pt-0 dark:border-white/10 md:dark:border-white/10">
      <div className="relative flex h-14 items-center gap-2 px-3 md:h-full md:px-5">
        <Link to="/" className="flex shrink-0 items-center gap-2.5">
          <span className="bg-brand text-brand-foreground grid size-9 place-items-center rounded-xl">
            <HugeiconsIcon icon={TrophyIcon} strokeWidth={2} className="size-5" />
          </span>
          <span className="text-base font-semibold tracking-tight">Sports</span>
        </Link>

        <nav
          aria-label="Principal"
          className="hidden md:absolute md:left-1/2 md:flex md:-translate-x-1/2 md:items-center md:gap-1"
        >
          {destinations.map((destination) => {
            const current = destination === active;
            return (
              <Link
                key={destination.label}
                to={destination.to}
                aria-current={current ? "page" : undefined}
                className={
                  current
                    ? "bg-primary text-primary-foreground rounded-full px-3.5 py-1.5 text-sm font-medium whitespace-nowrap"
                    : "text-muted-foreground hover:bg-muted hover:text-foreground rounded-full px-3.5 py-1.5 text-sm font-medium whitespace-nowrap transition-colors"
                }
              >
                {destination.label}
              </Link>
            );
          })}
        </nav>

        <div className="ml-auto flex shrink-0 items-center gap-1.5 md:gap-2">
          <ThemeToggle />
          <UserMenu user={user} />
        </div>
      </div>
    </header>
  );
}
