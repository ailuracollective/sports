import { useNavigate, useRouterState } from "@tanstack/react-router";
import { useEffect, useRef, useState } from "react";

import { Spinner } from "@/components/shadcn/spinner";
import { useSession } from "@/lib/api/queries";
import { Backdrop } from "./backdrop";
import { BottomNav } from "./shell/bottom-nav";
import { SiteHeader } from "./shell/site-header";

export function RequireSession({ children }: { children: React.ReactNode }) {
  const session = useSession();
  const navigate = useNavigate();
  const [ready, setReady] = useState(false);

  useEffect(() => setReady(true), []);

  useEffect(() => {
    if (ready && !session) void navigate({ to: "/login", replace: true });
  }, [navigate, ready, session]);

  if (!ready || !session) {
    return (
      <div className="bg-background flex min-h-screen items-center justify-center">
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

  // On phones main is the scroll container, so the document never moves and the
  // chrome stays put; a new page still has to start at the top of main.
  useEffect(() => {
    mainRef.current?.scrollTo(0, 0);
  }, [pathname]);

  return (
    <>
      <a
        href="#contenido"
        className="bg-background ring-border sr-only z-50 rounded-full px-3 py-2 text-sm font-medium ring-1 focus:not-sr-only focus:fixed focus:top-3 focus:left-3"
      >
        Saltar al contenido
      </a>
      <Backdrop />
      <div className="h-svh md:h-auto md:p-4 lg:p-5">
        <div className="glass-frame mx-auto flex h-full w-full flex-col overflow-hidden md:h-auto md:min-h-[calc(100svh-2rem)] md:rounded-[28px] lg:min-h-[calc(100svh-2.5rem)]">
          <SiteHeader />
          <main
            ref={mainRef}
            id="contenido"
            tabIndex={-1}
            className="min-h-0 min-w-0 flex-1 max-md:overflow-y-auto max-md:overscroll-contain"
          >
            <div className="mx-auto w-full max-w-7xl px-4 pt-5 pb-6 md:px-4 md:py-6 lg:px-8 lg:py-8">
              {children}
            </div>
          </main>
          <BottomNav />
        </div>
      </div>
    </>
  );
}
