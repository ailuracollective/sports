import { useNavigate, useRouterState } from "@tanstack/react-router";
import { useEffect, useRef } from "react";

import { Spinner } from "@/components/shadcn/spinner";
import { useSession } from "@/lib/api/session";
import { BottomNav } from "./shell/bottom-nav";
import { SiteHeader } from "./shell/site-header";

export function RequireSession({ children }: { children: React.ReactNode }) {
  const session = useSession();
  const navigate = useNavigate();

  useEffect(() => {
    if (!session) void navigate({ to: "/login", replace: true });
  }, [navigate, session]);

  if (!session) {
    return (
      <div className="bg-background flex min-h-svh items-center justify-center">
        <Spinner className="text-muted-foreground size-5" />
        <span className="sr-only">Cargando tu sesión</span>
      </div>
    );
  }
  return children;
}

export function AppShell({ children }: { children: React.ReactNode }) {
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  const mainRef = useRef<HTMLElement>(null);

  // A new page starts at the top of the scroll container, never halfway down.
  useEffect(() => {
    mainRef.current?.scrollTo(0, 0);
  }, [pathname]);

  return (
    <div className="bg-background text-foreground flex h-svh flex-col overflow-hidden">
      <a
        href="#contenido"
        className="bg-card text-foreground ring-border sr-only z-50 rounded-[2px] px-3 py-2 text-sm font-medium ring-1 focus:not-sr-only focus:fixed focus:top-3 focus:left-3"
      >
        Saltar al contenido
      </a>
      <SiteHeader />
      <main
        ref={mainRef}
        id="contenido"
        tabIndex={-1}
        className="min-h-0 min-w-0 flex-1 overflow-y-auto overscroll-contain"
      >
        <div className="mx-auto w-full max-w-[1360px] px-4 pt-6 pb-10 md:px-8 md:pt-8 md:pb-12">
          {children}
        </div>
      </main>
      <BottomNav />
    </div>
  );
}
