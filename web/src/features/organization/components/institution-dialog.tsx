import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/app/form-field";
import { ErrorNotice } from "@/components/app/page";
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/shadcn/select";
import { Spinner } from "@/components/shadcn/spinner";
import { Textarea } from "@/components/shadcn/textarea";

const NONE = "none";
const NEIGHBORHOOD_REQUIRED = "Selecciona un barrio";

const schema = z.object({
  name: z.string().min(1, "Introduce un nombre").max(120),
  description: z.string().max(255).optional(),
});

type FormInput = z.infer<typeof schema>;

export type InstitutionDialogValues = FormInput & { neighborhoodId: string };

export function InstitutionDialog({
  open,
  onOpenChange,
  title,
  description,
  initial,
  neighborhoods,
  submitLabel,
  isPending,
  error,
  onSubmit,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description?: string;
  initial?: { name: string; description: string; neighborhoodId?: string };
  neighborhoods: Array<{ id: string; name: string }>;
  submitLabel: string;
  isPending: boolean;
  error: unknown;
  onSubmit: (values: InstitutionDialogValues) => void;
}) {
  const [neighborhoodId, setNeighborhoodId] = useState(NONE);
  const [neighborhoodError, setNeighborhoodError] = useState<string>();
  const form = useForm<FormInput>({
    resolver: zodResolver(schema),
    defaultValues: { name: "", description: "" },
  });

  useEffect(() => {
    if (!open) return;
    form.reset({ name: initial?.name ?? "", description: initial?.description ?? "" });
    // react-doctor-disable-next-line react-doctor/no-adjust-state-on-prop-change
    setNeighborhoodId(initial?.neighborhoodId || NONE);
    // react-doctor-disable-next-line react-doctor/no-adjust-state-on-prop-change
    setNeighborhoodError(undefined);
  }, [form, initial, open]);

  const items = neighborhoods.map((neighborhood) => ({
    value: neighborhood.id,
    label: neighborhood.name,
  }));

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description ? <DialogDescription>{description}</DialogDescription> : null}
        </DialogHeader>

        <form
          className="space-y-4"
          onSubmit={form.handleSubmit((values) => {
            if (neighborhoodId === NONE) {
              setNeighborhoodError(NEIGHBORHOOD_REQUIRED);
              return;
            }
            setNeighborhoodError(undefined);
            onSubmit({ ...values, neighborhoodId });
          })}
        >
          <FormField label="Nombre" error={form.formState.errors.name?.message}>
            <Input autoFocus placeholder="Club Atlético" {...form.register("name")} />
          </FormField>
          <FormField
            label="Descripción"
            hint="Opcional."
            error={form.formState.errors.description?.message}
          >
            <Textarea rows={3} {...form.register("description")} />
          </FormField>
          <FormField
            label="Barrio"
            hint="Obligatorio. Cada institución pertenece a un barrio."
            error={neighborhoodError}
          >
            {(control) => (
              <Select
                items={items}
                value={neighborhoodId === NONE ? null : neighborhoodId}
                onValueChange={(value) => {
                  setNeighborhoodId(value ?? NONE);
                  setNeighborhoodError(undefined);
                }}
              >
                <SelectTrigger className="w-full" {...control}>
                  <SelectValue placeholder="Selecciona un barrio" />
                </SelectTrigger>
                <SelectContent>
                  {items.map((item) => (
                    <SelectItem key={item.value} value={item.value}>
                      {item.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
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
