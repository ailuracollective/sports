import { createFileRoute } from "@tanstack/react-router";

import { LoginPage } from "@/features/auth/pages/login";

export const Route = createFileRoute("/_auth/login")({
  head: () => ({ meta: [{ title: "Iniciar sesión · Sports" }] }),
  component: LoginPage,
});
