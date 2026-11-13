import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation } from "@tanstack/react-query";
import { Link, useSearch } from "@tanstack/react-router";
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
import { auth } from "../api";

const schema = z.object({
  token: z.string().min(1, "Pega el token del correo"),
  password: z.string().min(8, "Mínimo 8 caracteres").max(72),
});

type ResetInput = z.infer<typeof schema>;

export function ResetPasswordPage() {
  const { token } = useSearch({ from: "/_auth/reset-password" });
  const form = useForm<ResetInput>({
    resolver: zodResolver(schema),
    defaultValues: { token, password: "" },
  });

  // react-doctor-disable-next-line react-doctor/query-mutation-missing-invalidation
  const reset = useMutation({
    mutationFn: (input: ResetInput) => auth.resetPassword(input.token, input.password),
  });

  return (
    <Card>
      <CardHeader>
        <CardTitle>
          <h1 className="page-title text-3xl">Restablecer contraseña</h1>
        </CardTitle>
        <CardDescription>Usa el token del correo de restablecimiento.</CardDescription>
      </CardHeader>
      <CardContent>
        {reset.isSuccess ? (
          <p className="text-sm">
            Contraseña actualizada.{" "}
            <Link to="/login" className="underline">
              Iniciar sesión
            </Link>
            .
          </p>
        ) : (
          <form className="space-y-4" onSubmit={form.handleSubmit((input) => reset.mutate(input))}>
            <FormField label="Token" error={form.formState.errors.token?.message}>
              <Input autoComplete="one-time-code" {...form.register("token")} />
            </FormField>
            <FormField
              label="Nueva contraseña"
              hint="Entre 8 y 72 caracteres."
              error={form.formState.errors.password?.message}
            >
              <Input type="password" autoComplete="new-password" {...form.register("password")} />
            </FormField>

            {reset.error ? <ErrorNotice error={reset.error} /> : null}

            <Button type="submit" className="w-full" disabled={reset.isPending}>
              {reset.isPending ? <Spinner /> : null}
              Establecer contraseña
            </Button>
          </form>
        )}
      </CardContent>
    </Card>
  );
}
