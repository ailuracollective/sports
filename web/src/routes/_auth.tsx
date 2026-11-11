import { Link, Outlet, createFileRoute } from "@tanstack/react-router";

import { Backdrop } from "@/components/app/backdrop";

export const Route = createFileRoute("/_auth")({ component: AuthLayout });

function AuthLayout() {
  return (
    <div className="flex min-h-svh flex-col items-center justify-center gap-6 px-4 pt-[max(1rem,env(safe-area-inset-top))] pb-[max(1rem,env(safe-area-inset-bottom))]">
      <Backdrop />
      <Link to="/login" className="text-base font-semibold tracking-tight">
        Sports
      </Link>
      <div className="w-full max-w-sm">
        <Outlet />
      </div>
    </div>
  );
}
