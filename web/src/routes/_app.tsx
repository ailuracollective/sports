import { Outlet, createFileRoute } from "@tanstack/react-router";

import { AppShell, RequireSession } from "@/components/app/app-shell";

export const Route = createFileRoute("/_app")({ component: AppLayout });

function AppLayout() {
  return (
    <RequireSession>
      <AppShell>
        <Outlet />
      </AppShell>
    </RequireSession>
  );
}
