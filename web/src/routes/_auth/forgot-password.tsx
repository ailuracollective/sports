import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation } from "@tanstack/react-query";
import { Link, createFileRoute } from "@tanstack/react-router";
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
import { auth } from "@/lib/api/resources";

const schema = z.object({ email: z.email("Introduce un correo válido") });

type ForgotInput = z.infer<typeof schema>;

export const Route = createFileRoute("/_auth/forgot-password")({
  head: () => ({ meta: [{ title: "Recuperar contraseña · Sports" }] }),
  component: ForgotPasswordPage,
});

function ForgotPasswordPage() {
  const form = useForm<ForgotInput>({
    resolver: zodResolver(schema),
    defaultValues: { email: "" },
  });

  const request = useMutation({
    mutationFn: (input: ForgotInput) => auth.forgotPassword(input.email),
  });

  return (
    <Card>
      <CardHeader>
        <CardTitle>
          <h1 className="text-base font-medium">He olvidado mi contraseña</h1>
        </CardTitle>
        <CardDescription>
          Enviamos un enlace de restablecimiento si la cuenta existe.
        </CardDescription>
      </CardHeader>
      <CardContent>
        {request.isSuccess ? (
          <p className="text-sm">
            Si la cuenta existe, el enlace de restablecimiento va en camino. Comprueba la dirección
            y vuelve a intentarlo si no llega.
          </p>
        ) : (
          <form
            className="space-y-4"
            onSubmit={form.handleSubmit((input) => request.mutate(input))}
          >
            <FormField label="Correo" error={form.formState.errors.email?.message}>
              <Input type="email" autoComplete="email" {...form.register("email")} />
            </FormField>

            {request.error ? <ErrorNotice error={request.error} /> : null}

            <Button type="submit" className="w-full" disabled={request.isPending}>
              {request.isPending ? <Spinner /> : null}
              Enviar enlace
            </Button>
          </form>
        )}

        <div className="text-muted-foreground mt-4 text-sm">
          <Link to="/login" className="underline-offset-4 hover:text-foreground hover:underline">
            Volver al inicio de sesión
          </Link>
        </div>
      </CardContent>
    </Card>
  );
}
