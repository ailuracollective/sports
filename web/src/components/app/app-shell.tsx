import { useNavigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";

import { SidebarInset, SidebarProvider } from "@/components/shadcn/sidebar";
import { useSession } from "@/lib/api/queries";
import { Loading } from "./page";
import { AppSidebar } from "./shell/app-sidebar";
import { SiteHeader } from "./shell/site-header";

export function RequireSession({ children }: { children: React.ReactNode }) {
  const session = useSession();
  const navigate = useNavigate();
  const [ready, setReady] = useState(false);

  useEffect(() => setReady(true), []);

  useEffect(() => {
    if (ready && !session) void navigate({ to: "/login", replace: true });
  }, [navigate, ready, session]);

  if (!ready || !session) return <Loading />;
  return children;
}

export function AppShell({ children }: { children: React.ReactNode }) {
  return (
    <SidebarProvider>
      <AppSidebar />
      <SidebarInset>
        <SiteHeader />
        <div className="flex-1 p-4 lg:p-6">{children}</div>
      </SidebarInset>
    </SidebarProvider>
  );
}
