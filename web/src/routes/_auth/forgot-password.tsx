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
import { auth } from "@/lib/api/resources";

const schema = z.object({ email: z.email() });

type ForgotInput = z.infer<typeof schema>;

export const Route = createFileRoute("/_auth/forgot-password")({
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
        <CardTitle>Forgot password</CardTitle>
        <CardDescription>We email a reset link when the account exists.</CardDescription>
      </CardHeader>
      <CardContent>
        {request.isSuccess ? (
          <p className="text-sm">
            If that account exists, a reset link is on its way. Check the address and try again
            otherwise.
          </p>
        ) : (
          <form
            className="space-y-4"
            onSubmit={form.handleSubmit((input) => request.mutate(input))}
          >
            <FormField label="Email" error={form.formState.errors.email?.message}>
              <Input type="email" autoComplete="email" {...form.register("email")} />
            </FormField>

            {request.error ? <ErrorNotice error={request.error} /> : null}

            <Button type="submit" className="w-full" disabled={request.isPending}>
              {request.isPending ? "Sending…" : "Send reset link"}
            </Button>
          </form>
        )}

        <div className="text-muted-foreground mt-4 text-sm">
          <Link to="/login" className="hover:text-foreground">
            Back to sign in
          </Link>
        </div>
      </CardContent>
    </Card>
  );
}
