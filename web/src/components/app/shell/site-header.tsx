import { Link, useRouterState } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import { TrophyIcon } from "@hugeicons/core-free-icons";

import { ThemeToggle } from "@/components/app/theme-toggle";
import { useMe } from "@/lib/api/queries";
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
    <header className="border-border/70 relative flex shrink-0 flex-wrap items-center gap-x-2 gap-y-2 border-b px-3 py-2 md:h-16 md:flex-nowrap md:px-5 md:py-0">
      <Link to="/" className="flex shrink-0 items-center gap-2.5">
        <span className="bg-brand text-brand-foreground grid size-9 place-items-center rounded-xl">
          <HugeiconsIcon icon={TrophyIcon} strokeWidth={2} className="size-5" />
        </span>
        <span className="text-base font-semibold tracking-tight">Sports</span>
      </Link>

      <nav
        aria-label="Principal"
        className="order-last -mx-1 flex w-full min-w-0 items-center gap-1 overflow-x-auto px-1 md:absolute md:left-1/2 md:order-none md:w-auto md:-translate-x-1/2 md:px-0"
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

      <div className="ml-auto flex shrink-0 items-center gap-2 md:order-3">
        <ThemeToggle />
        <UserMenu user={user} />
      </div>
    </header>
  );
}
