import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

import { DatePicker } from "@/components/app/date-picker";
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
import { Spinner } from "@/components/shadcn/spinner";
import { Switch } from "@/components/shadcn/switch";
import { todayISO } from "@/lib/format";

const schema = z.object({
  first_name: z.string().trim().min(1, "Introduce los nombres").max(120),
  last_name: z.string().trim().min(1, "Introduce los apellidos").max(120),
  document_number: z.string().trim().min(1, "Introduce el número de documento").max(30),
  foreigner: z.boolean(),
  birth_date: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Selecciona una fecha"),
});

export type AthleteInput = z.infer<typeof schema>;

export function AthleteDialog({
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
  initial?: AthleteInput;
  submitLabel: string;
  isPending: boolean;
  error: unknown;
  onSubmit: (values: AthleteInput) => void;
}) {
  const form = useForm<AthleteInput>({
    resolver: zodResolver(schema),
    defaultValues: {
      first_name: "",
      last_name: "",
      document_number: "",
      foreigner: false,
      birth_date: "",
    },
  });

  useEffect(() => {
    if (open) {
      form.reset({
        first_name: initial?.first_name ?? "",
        last_name: initial?.last_name ?? "",
        document_number: initial?.document_number ?? "",
        foreigner: initial?.foreigner ?? false,
        birth_date: initial?.birth_date ?? "",
      });
    }
  }, [form, initial, open]);

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description ? <DialogDescription>{description}</DialogDescription> : null}
        </DialogHeader>

        <form className="space-y-4" onSubmit={form.handleSubmit((values) => onSubmit(values))}>
          <div className="grid grid-cols-2 gap-3">
            <FormField label="Nombres" error={form.formState.errors.first_name?.message}>
              <Input autoFocus placeholder="Ada" {...form.register("first_name")} />
            </FormField>
            <FormField label="Apellidos" error={form.formState.errors.last_name?.message}>
              <Input placeholder="Lovelace" {...form.register("last_name")} />
            </FormField>
          </div>
          <FormField
            label="Número de cédula"
            hint="Para extranjeros, el número de pasaporte u otro documento."
            error={form.formState.errors.document_number?.message}
          >
            <Input placeholder="0102030405" {...form.register("document_number")} />
          </FormField>
          <FormField label="Extranjero" hint="Marca si el documento no es una cédula nacional.">
            {(control) => (
              <Controller
                control={form.control}
                name="foreigner"
                render={({ field }) => (
                  <Switch
                    id={control.id}
                    aria-invalid={control["aria-invalid"]}
                    aria-describedby={control["aria-describedby"]}
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                )}
              />
            )}
          </FormField>
          <FormField
            label="Fecha de nacimiento"
            hint="Se usa para clasificar la edad en la fecha de referencia de cada temporada."
            error={form.formState.errors.birth_date?.message}
          >
            {(control) => (
              <Controller
                control={form.control}
                name="birth_date"
                render={({ field }) => (
                  <DatePicker
                    {...control}
                    value={field.value}
                    onChange={field.onChange}
                    placeholder="Selecciona la fecha de nacimiento"
                    maxDate={todayISO()}
                  />
                )}
              />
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
