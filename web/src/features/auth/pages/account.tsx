import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation } from "@tanstack/react-query";
import { HugeiconsIcon } from "@hugeicons/react";
import { CheckmarkCircle02Icon } from "@hugeicons/core-free-icons";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/app/form-field";
import { ErrorNotice, PageHeader } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/shadcn/card";
import { Input } from "@/components/shadcn/input";
import { Skeleton } from "@/components/shadcn/skeleton";
import { Spinner } from "@/components/shadcn/spinner";
import { formatDate } from "@/lib/format";
import { auth } from "../api";
import { useMe } from "../queries";

const schema = z
  .object({
    currentPassword: z.string().min(1, "Introduce tu contraseña actual"),
    newPassword: z.string().min(8, "Mínimo 8 caracteres").max(72),
    confirmPassword: z.string(),
  })
  .refine((values) => values.newPassword === values.confirmPassword, {
    path: ["confirmPassword"],
    message: "Las contraseñas no coinciden",
  });

type ChangeInput = z.infer<typeof schema>;

export function AccountPage() {
  const me = useMe();
  const form = useForm<ChangeInput>({
    resolver: zodResolver(schema),
    defaultValues: { currentPassword: "", newPassword: "", confirmPassword: "" },
  });

  // react-doctor-disable-next-line react-doctor/query-mutation-missing-invalidation
  const change = useMutation({
    mutationFn: (input: ChangeInput) =>
      auth.changePassword(input.currentPassword, input.newPassword),
    onSuccess: () => form.reset(),
  });

  return (
    <div className="space-y-6">
      <PageHeader title="Cuenta" description="Tu perfil y tu contraseña." />

      <Card>
        <CardHeader>
          <CardTitle>Perfil</CardTitle>
          <CardDescription>
            Solo lectura. La API no expone un endpoint para editar el perfil.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <dl className="grid gap-2 text-sm sm:grid-cols-[8rem_1fr]">
            <dt className="text-muted-foreground">Nombre</dt>
            <dd>
              {me.isPending ? (
                <Skeleton className="h-4 w-40 max-w-full" />
              ) : (
                (me.data?.data.attributes.name ?? "…")
              )}
            </dd>
            <dt className="text-muted-foreground">Correo</dt>
            <dd className="break-all">
              {me.isPending ? (
                <Skeleton className="h-4 w-56 max-w-full" />
              ) : (
                (me.data?.data.attributes.email ?? "…")
              )}
            </dd>
            <dt className="text-muted-foreground">Creada</dt>
            <dd className="tabular-nums">
              {me.isPending ? (
                <Skeleton className="h-4 w-24" />
              ) : me.data ? (
                formatDate(me.data.data.attributes.created_at)
              ) : (
                "…"
              )}
            </dd>
          </dl>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Cambiar contraseña</CardTitle>
          <CardDescription>
            Las demás sesiones siguen abiertas; la API no las revoca.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form
            className="max-w-sm space-y-4"
            onSubmit={form.handleSubmit((input) => change.mutate(input))}
          >
            <FormField
              label="Contraseña actual"
              error={form.formState.errors.currentPassword?.message}
            >
              <Input
                type="password"
                autoComplete="current-password"
                {...form.register("currentPassword")}
              />
            </FormField>
            <FormField label="Nueva contraseña" error={form.formState.errors.newPassword?.message}>
              <Input
                type="password"
                autoComplete="new-password"
                {...form.register("newPassword")}
              />
            </FormField>
            <FormField
              label="Confirmar nueva contraseña"
              error={form.formState.errors.confirmPassword?.message}
            >
              <Input
                type="password"
                autoComplete="new-password"
                {...form.register("confirmPassword")}
              />
            </FormField>

            {change.error ? <ErrorNotice error={change.error} /> : null}
            {change.isSuccess ? (
              <p className="text-success flex items-center gap-1.5 text-sm" role="status">
                <HugeiconsIcon icon={CheckmarkCircle02Icon} strokeWidth={2} className="size-4" />
                Contraseña actualizada.
              </p>
            ) : null}

            <Button type="submit" disabled={change.isPending}>
              {change.isPending ? <Spinner /> : null}
              Cambiar contraseña
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
