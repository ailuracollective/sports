import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/app/form-field";
import { ErrorNotice, PageHeader } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/shadcn/card";
import { Input } from "@/components/shadcn/input";
import { useMe } from "@/lib/api/queries";
import { auth } from "@/lib/api/resources";

const schema = z
  .object({
    currentPassword: z.string().min(1, "Enter your current password"),
    newPassword: z.string().min(8, "At least 8 characters").max(72),
    confirmPassword: z.string(),
  })
  .refine((values) => values.newPassword === values.confirmPassword, {
    path: ["confirmPassword"],
    message: "Passwords do not match",
  });

type ChangeInput = z.infer<typeof schema>;

export const Route = createFileRoute("/_app/account")({ component: AccountPage });

function AccountPage() {
  const me = useMe();
  const form = useForm<ChangeInput>({
    resolver: zodResolver(schema),
    defaultValues: { currentPassword: "", newPassword: "", confirmPassword: "" },
  });

  const change = useMutation({
    mutationFn: (input: ChangeInput) =>
      auth.changePassword(input.currentPassword, input.newPassword),
    onSuccess: () => form.reset(),
  });

  return (
    <div className="space-y-6">
      <PageHeader title="Account" description="Your profile and password." />

      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Profile</CardTitle>
        </CardHeader>
        <CardContent className="space-y-1 text-sm">
          <p>{me.data?.data.attributes.name ?? "…"}</p>
          <p className="text-muted-foreground">{me.data?.data.attributes.email}</p>
          {me.data ? (
            <p className="text-muted-foreground text-xs">
              Created {new Date(me.data.data.attributes.created_at).toLocaleString()}
            </p>
          ) : null}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Change password</CardTitle>
        </CardHeader>
        <CardContent>
          <form
            className="max-w-sm space-y-4"
            onSubmit={form.handleSubmit((input) => change.mutate(input))}
          >
            <FormField
              label="Current password"
              error={form.formState.errors.currentPassword?.message}
            >
              <Input
                type="password"
                autoComplete="current-password"
                {...form.register("currentPassword")}
              />
            </FormField>
            <FormField label="New password" error={form.formState.errors.newPassword?.message}>
              <Input
                type="password"
                autoComplete="new-password"
                {...form.register("newPassword")}
              />
            </FormField>
            <FormField
              label="Confirm new password"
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
              <p className="text-sm text-emerald-600">Password updated.</p>
            ) : null}

            <Button type="submit" disabled={change.isPending}>
              {change.isPending ? "Saving…" : "Change password"}
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
