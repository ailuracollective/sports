import { Link, Outlet, createFileRoute } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import { TrophyIcon } from "@hugeicons/core-free-icons";

export const Route = createFileRoute("/_auth")({ component: AuthLayout });

function AuthLayout() {
  return (
    <div className="bg-background flex min-h-svh flex-col items-center justify-center gap-6 px-4 pt-[max(1rem,env(safe-area-inset-top))] pb-[max(1rem,env(safe-area-inset-bottom))]">
      <Link to="/login" className="flex items-center gap-2.5" aria-label="Sports">
        <span className="bg-brand text-brand-foreground grid size-8 place-items-center rounded-[3px]">
          <HugeiconsIcon icon={TrophyIcon} strokeWidth={2} className="size-5" />
        </span>
        <span className="grid leading-none">
          <span className="page-title text-2xl tracking-[0.04em]">Sports</span>
          <span className="text-muted-foreground font-mono text-[8px] tracking-[0.16em] uppercase">
            Registro federativo
          </span>
        </span>
      </Link>
      <div className="w-full max-w-sm">
        <Outlet />
      </div>
      <p className="text-muted-foreground text-[10px]">
        Federación · campeonatos, equipos y jugadores
      </p>
    </div>
  );
}
