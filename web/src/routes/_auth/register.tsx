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
  name: z.string().min(1, "Introduce tu nombre").max(120),
  email: z.email("Introduce un correo válido"),
  password: z.string().min(8, "Mínimo 8 caracteres").max(72),
});

type RegisterInput = z.infer<typeof schema>;

export const Route = createFileRoute("/_auth/register")({
  head: () => ({ meta: [{ title: "Crear cuenta · Sports" }] }),
  component: RegisterPage,
});

function RegisterPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const form = useForm<RegisterInput>({
    resolver: zodResolver(schema),
    defaultValues: { name: "", email: "", password: "" },
  });

  const register = useMutation({
    mutationFn: async (input: RegisterInput) => {
      await auth.register(input.email, input.name, input.password);
      try {
        await auth.login(input.email, input.password);
      } catch {
        throw new Error(
          "La cuenta se ha creado, pero no se pudo iniciar sesión. Entra con tu correo y contraseña.",
        );
      }
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.me });
      await navigate({ to: "/" });
    },
  });

  return (
    <Card>
      <CardHeader>
        <CardTitle>
          <h1 className="text-base font-medium">Crear cuenta</h1>
        </CardTitle>
        <CardDescription>
          Las cuentas nuevas empiezan sin permisos de administración.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <form className="space-y-4" onSubmit={form.handleSubmit((input) => register.mutate(input))}>
          <FormField label="Nombre" error={form.formState.errors.name?.message}>
            <Input autoComplete="name" {...form.register("name")} />
          </FormField>
          <FormField label="Correo" error={form.formState.errors.email?.message}>
            <Input type="email" autoComplete="email" {...form.register("email")} />
          </FormField>
          <FormField
            label="Contraseña"
            hint="Entre 8 y 72 caracteres."
            error={form.formState.errors.password?.message}
          >
            <Input type="password" autoComplete="new-password" {...form.register("password")} />
          </FormField>

          {register.error ? <ErrorNotice error={register.error} /> : null}

          <Button type="submit" className="w-full" disabled={register.isPending}>
            {register.isPending ? <Spinner /> : null}
            Crear cuenta
          </Button>
        </form>

        <div className="text-muted-foreground mt-4 text-sm">
          <Link to="/login" className="underline-offset-4 hover:text-foreground hover:underline">
            Volver al inicio de sesión
          </Link>
        </div>
      </CardContent>
    </Card>
  );
}
