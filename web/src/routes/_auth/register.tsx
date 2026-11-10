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
import { queryKeys } from "@/lib/api/queries";
import { auth } from "@/lib/api/resources";

const schema = z.object({
  name: z.string().min(1, "Enter your name").max(120),
  email: z.email(),
  password: z.string().min(8, "At least 8 characters").max(72),
});

type RegisterInput = z.infer<typeof schema>;

export const Route = createFileRoute("/_auth/register")({ component: RegisterPage });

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
      await auth.login(input.email, input.password);
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.me });
      await navigate({ to: "/" });
    },
  });

  return (
    <Card>
      <CardHeader>
        <CardTitle>Create account</CardTitle>
        <CardDescription>The first account has no admin permissions.</CardDescription>
      </CardHeader>
      <CardContent>
        <form className="space-y-4" onSubmit={form.handleSubmit((input) => register.mutate(input))}>
          <FormField label="Name" error={form.formState.errors.name?.message}>
            <Input autoComplete="name" {...form.register("name")} />
          </FormField>
          <FormField label="Email" error={form.formState.errors.email?.message}>
            <Input type="email" autoComplete="email" {...form.register("email")} />
          </FormField>
          <FormField
            label="Password"
            hint="Between 8 and 72 characters."
            error={form.formState.errors.password?.message}
          >
            <Input type="password" autoComplete="new-password" {...form.register("password")} />
          </FormField>

          {register.error ? <ErrorNotice error={register.error} /> : null}

          <Button type="submit" className="w-full" disabled={register.isPending}>
            {register.isPending ? "Creating…" : "Create account"}
          </Button>
        </form>

        <div className="text-muted-foreground mt-4 text-sm">
          <Link to="/login" className="hover:text-foreground">
            Back to sign in
          </Link>
        </div>
      </CardContent>
    </Card>
  );
}
