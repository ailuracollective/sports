import { createFileRoute } from "@tanstack/react-router";

import { RegisterPage } from "@/features/auth/pages/register";

export const Route = createFileRoute("/_auth/register")({
  head: () => ({ meta: [{ title: "Crear cuenta · Sports" }] }),
  component: RegisterPage,
});
