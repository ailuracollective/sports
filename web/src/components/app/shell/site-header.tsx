import { Link, useRouterState } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import { Calendar03Icon, TrophyIcon } from "@hugeicons/core-free-icons";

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
    <header className="bg-bar text-bar-foreground border-brand sticky top-0 z-40 border-b-4">
      <div className="relative mx-auto flex h-16 w-full max-w-[1400px] items-center gap-3 px-4 lg:gap-5 lg:px-8">
        <Link to="/" className="flex shrink-0 items-center gap-2.5" aria-label="Sports, resumen">
          <span className="bg-brand text-brand-foreground grid size-8 place-items-center rounded-[3px]">
            <HugeiconsIcon icon={TrophyIcon} strokeWidth={2} className="size-5" />
          </span>
          <span className="grid leading-none">
            <span className="page-title text-[1.35rem] tracking-[0.04em]">Sports</span>
            <span className="text-bar-foreground/55 hidden font-mono text-[8px] tracking-[0.18em] uppercase lg:block">
              Registro federativo
            </span>
          </span>
        </Link>

        <nav aria-label="Principal" className="hidden h-16 items-stretch md:flex">
          {destinations.map((destination) => {
            const current = destination === active;
            return (
              <Link
                key={destination.label}
                to={destination.to}
                aria-current={current ? "page" : undefined}
                className={
                  current
                    ? "text-bar-foreground relative flex items-center px-2 text-[12px] font-semibold tracking-[0.01em] whitespace-nowrap lg:px-3.5 lg:text-[13px]"
                    : "text-bar-foreground/60 hover:text-bar-foreground relative flex items-center px-2 text-[12px] font-medium tracking-[0.01em] whitespace-nowrap transition-colors lg:px-3.5 lg:text-[13px]"
                }
              >
                {destination.label}
                {current ? (
                  <span aria-hidden="true" className="bg-lane absolute inset-x-3 bottom-0 h-1" />
                ) : null}
              </Link>
            );
          })}
        </nav>

        <div className="ml-auto flex shrink-0 items-center gap-1.5 md:gap-2">
          <Link
            to="/seasons"
            className="border-bar-foreground/25 text-bar-foreground/75 hover:border-bar-foreground/50 hover:text-bar-foreground hidden items-center gap-1.5 border px-2 py-1 font-mono text-[10px] tracking-[0.08em] uppercase transition-colors lg:flex"
          >
            <HugeiconsIcon icon={Calendar03Icon} strokeWidth={2} className="size-3.5" />
            Temporada
          </Link>
          <ThemeToggle />
          <UserMenu user={user} />
        </div>
      </div>
    </header>
  );
}
