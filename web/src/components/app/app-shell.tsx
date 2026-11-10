import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";

import { Button } from "@/components/shadcn/button";
import { useMe, useSession } from "@/lib/api/queries";
import { auth } from "@/lib/api/resources";
import { setSession } from "@/lib/api/session";
import { Loading } from "./page";

const navigation = [
  { to: "/", label: "Overview" },
  { to: "/users", label: "Users" },
  { to: "/roles", label: "Roles" },
  { to: "/permissions", label: "Permissions" },
  { to: "/disciplines", label: "Disciplines" },
  { to: "/capabilities", label: "Capabilities" },
  { to: "/rulesets/new", label: "Rulesets" },
  { to: "/account", label: "Account" },
] as const;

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
  const { data: me } = useMe();
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  const logout = useMutation({
    mutationFn: () => auth.logout(),
    onSettled: () => {
      setSession(null);
      queryClient.clear();
      void navigate({ to: "/login", replace: true });
    },
  });

  return (
    <div className="min-h-screen">
      <header className="bg-background/80 sticky top-0 z-10 border-b backdrop-blur">
        <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-3">
          <Link to="/" className="text-sm font-semibold tracking-tight">
            Sports
          </Link>
          <div className="flex items-center gap-3">
            <span className="text-muted-foreground hidden text-sm sm:inline">
              {me?.data.attributes.email}
            </span>
            <Button
              variant="outline"
              size="sm"
              disabled={logout.isPending}
              onClick={() => logout.mutate()}
            >
              Sign out
            </Button>
          </div>
        </div>
        <nav className="mx-auto flex max-w-6xl gap-1 overflow-x-auto px-4 pb-2">
          {navigation.map((item) => (
            <Link
              key={item.to}
              to={item.to}
              className="text-muted-foreground hover:bg-muted hover:text-foreground rounded-xl px-2.5 py-1 text-sm whitespace-nowrap"
              activeProps={{
                className: "bg-muted text-foreground rounded-xl px-2.5 py-1 text-sm",
              }}
            >
              {item.label}
            </Link>
          ))}
        </nav>
      </header>
      <main className="mx-auto max-w-6xl px-4 py-6">{children}</main>
    </div>
  );
}
