import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Link, createFileRoute, useNavigate } from "@tanstack/react-router";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/app/form-field";
import { ErrorNotice } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/shadcn/card";
import { Input } from "@/components/shadcn/input";
import { Spinner } from "@/components/shadcn/spinner";
import { queryKeys } from "@/lib/api/queries";
import { auth } from "@/lib/api/resources";

const schema = z.object({
  email: z.email("Introduce un correo válido"),
  password: z.string().min(1, "Introduce tu contraseña"),
});

type LoginInput = z.infer<typeof schema>;

export const Route = createFileRoute("/_auth/login")({
  head: () => ({ meta: [{ title: "Iniciar sesión · Sports" }] }),
  component: LoginPage,
});

function LoginPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const form = useForm<LoginInput>({
    resolver: zodResolver(schema),
    defaultValues: { email: "", password: "" },
  });

  const login = useMutation({
    mutationFn: (input: LoginInput) => auth.login(input.email, input.password),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.me });
      await navigate({ to: "/" });
    },
  });

  return (
    <Card>
      <CardHeader>
        <CardTitle>
          <h1 className="text-base font-medium">Iniciar sesión</h1>
        </CardTitle>
        <CardDescription>Entra con tu cuenta de Sports.</CardDescription>
      </CardHeader>
      <CardContent>
        <form className="space-y-4" onSubmit={form.handleSubmit((input) => login.mutate(input))}>
          <FormField label="Correo" error={form.formState.errors.email?.message}>
            <Input type="email" autoComplete="email" {...form.register("email")} />
          </FormField>
          <FormField label="Contraseña" error={form.formState.errors.password?.message}>
            <Input type="password" autoComplete="current-password" {...form.register("password")} />
          </FormField>

          {login.error ? <ErrorNotice error={login.error} /> : null}

          <Button type="submit" className="w-full" disabled={login.isPending}>
            {login.isPending ? <Spinner /> : null}
            Entrar
          </Button>
        </form>

        <div className="text-muted-foreground mt-4 flex justify-between text-sm">
          <Link to="/register" className="underline-offset-4 hover:text-foreground hover:underline">
            Crear cuenta
          </Link>
          <Link
            to="/forgot-password"
            className="underline-offset-4 hover:text-foreground hover:underline"
          >
            He olvidado mi contraseña
          </Link>
        </div>
      </CardContent>
    </Card>
  );
}
