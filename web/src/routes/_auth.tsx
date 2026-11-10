import { Link, Outlet, createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_auth")({ component: AuthLayout });

function AuthLayout() {
  return (
    <div className="flex min-h-screen items-center justify-center p-4">
      <div className="w-full max-w-sm space-y-6">
        <Link to="/login" className="block text-center text-lg font-semibold tracking-tight">
          Sports
        </Link>
        <Outlet />
      </div>
    </div>
  );
}
