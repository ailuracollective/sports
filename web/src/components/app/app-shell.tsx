import { useNavigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";

import { Spinner } from "@/components/shadcn/spinner";
import { useSession } from "@/lib/api/queries";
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
  return (
    <>
      <a
        href="#contenido"
        className="bg-background ring-border sr-only z-50 rounded-full px-3 py-2 text-sm font-medium ring-1 focus:not-sr-only focus:fixed focus:top-3 focus:left-3"
      >
        Saltar al contenido
      </a>
      <div className="bg-background min-h-svh p-3 sm:p-4 lg:p-5">
        <div className="bg-card ring-border/70 mx-auto flex min-h-[calc(100svh-1.5rem)] w-full flex-col overflow-hidden rounded-[28px] ring-1 sm:min-h-[calc(100svh-2rem)] lg:min-h-[calc(100svh-2.5rem)]">
          <SiteHeader />
          <main id="contenido" tabIndex={-1} className="min-w-0 flex-1">
            <div className="mx-auto w-full max-w-7xl px-4 py-6 lg:px-8 lg:py-8">{children}</div>
          </main>
        </div>
      </div>
    </>
  );
}
