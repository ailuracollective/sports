import { createFileRoute } from "@tanstack/react-router";

import { ResetPasswordPage } from "@/features/auth/pages/reset-password";

export const Route = createFileRoute("/_auth/reset-password")({
  head: () => ({ meta: [{ title: "Restablecer contraseña · Sports" }] }),
  validateSearch: (search: Record<string, unknown>) => ({
    token: typeof search.token === "string" ? search.token : "",
  }),
  component: ResetPasswordPage,
});
