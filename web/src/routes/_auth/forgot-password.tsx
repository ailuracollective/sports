import { createFileRoute } from "@tanstack/react-router";

import { ForgotPasswordPage } from "@/features/auth/pages/forgot-password";

export const Route = createFileRoute("/_auth/forgot-password")({
  head: () => ({ meta: [{ title: "Recuperar contraseña · Sports" }] }),
  component: ForgotPasswordPage,
});
