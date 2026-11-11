import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { ErrorNotice } from "@/components/app/page";
import { FormField } from "@/components/app/form-field";
import { Button } from "@/components/shadcn/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/shadcn/dialog";
import { Input } from "@/components/shadcn/input";
import { Spinner } from "@/components/shadcn/spinner";
import { Textarea } from "@/components/shadcn/textarea";

const schema = z.object({
  name: z.string().min(3, "Mínimo 3 caracteres").max(100),
  description: z.string().max(255).optional(),
});

export type NamedResourceInput = z.infer<typeof schema>;

export function NamedResourceDialog({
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
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description ? <DialogDescription>{description}</DialogDescription> : null}
        </DialogHeader>

        <form className="space-y-4" onSubmit={form.handleSubmit((values) => onSubmit(values))}>
          <FormField label="Nombre" error={form.formState.errors.name?.message}>
            <Input autoFocus {...form.register("name")} />
          </FormField>
          <FormField label="Descripción" error={form.formState.errors.description?.message}>
            <Textarea rows={3} {...form.register("description")} />
          </FormField>

          {error ? <ErrorNotice error={error} /> : null}

          <DialogFooter>
            <Button type="button" variant="ghost" onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
            <Button type="submit" disabled={isPending}>
              {isPending ? <Spinner /> : null}
              {submitLabel}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
