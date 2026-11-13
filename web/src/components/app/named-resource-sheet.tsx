import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/app/form-field";
import { FormSheet } from "@/components/app/form-sheet";
import { Input } from "@/components/shadcn/input";
import { Textarea } from "@/components/shadcn/textarea";

const schema = z.object({
  name: z.string().trim().min(3, "Mínimo 3 caracteres").max(120),
  description: z.string().trim().max(255).optional(),
});

export type NamedResourceInput = z.infer<typeof schema>;

/** The shared name-and-description form for institutions, teams, roles and catalogs. */
export function NamedResourceSheet({
  open,
  onOpenChange,
  title,
  description,
  initial,
  submitLabel,
  isPending,
  error,
  onSubmit,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description?: string;
  initial?: NamedResourceInput;
  submitLabel: string;
  isPending: boolean;
  error: unknown;
  onSubmit: (values: NamedResourceInput) => void;
}) {
  const form = useForm<NamedResourceInput>({
    resolver: zodResolver(schema),
    defaultValues: { name: "", description: "" },
  });

  useEffect(() => {
    if (open) form.reset({ name: initial?.name ?? "", description: initial?.description ?? "" });
  }, [form, initial, open]);

  return (
    <FormSheet
      open={open}
      onOpenChange={onOpenChange}
      title={title}
      description={description}
      submitLabel={submitLabel}
      isPending={isPending}
      error={error}
      onSubmit={form.handleSubmit((values) => onSubmit(values))}
    >
      <FormField label="Nombre" error={form.formState.errors.name?.message}>
        <Input
          autoFocus
          aria-invalid={Boolean(form.formState.errors.name)}
          {...form.register("name")}
        />
      </FormField>
      <FormField label="Descripción" error={form.formState.errors.description?.message}>
        <Textarea rows={3} {...form.register("description")} />
      </FormField>
    </FormSheet>
  );
}
