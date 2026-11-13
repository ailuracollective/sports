import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect } from "react";
import { Controller, useFieldArray, useForm } from "react-hook-form";
import { z } from "zod";
import { Link } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import { Add01Icon, Delete02Icon } from "@hugeicons/core-free-icons";

import { DatePicker } from "@/components/app/date-picker";
import { FormField } from "@/components/app/form-field";
import { FormMessage } from "@/components/app/form-message";
import { FormSheet } from "@/components/app/form-sheet";
import { Button } from "@/components/shadcn/button";
import { Input } from "@/components/shadcn/input";
import { Switch } from "@/components/shadcn/switch";
import { todayISO } from "@/lib/format";

const dateField = z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Selecciona una fecha");

const athleteRow = z.object({
  first_name: z.string().trim().min(1, "Introduce los nombres").max(120),
  last_name: z.string().trim().min(1, "Introduce los apellidos").max(120),
  document_number: z.string().trim().min(1, "Introduce el documento").max(30),
  foreigner: z.boolean(),
  birth_date: dateField,
});

const schema = z.object({
  start_date: dateField,
  athletes: z.array(athleteRow).min(1).max(50),
});

type FormInput = z.infer<typeof schema>;

const emptyAthlete = (): FormInput["athletes"][number] => ({
  first_name: "",
  last_name: "",
  document_number: "",
  foreigner: false,
  birth_date: "",
});

export type BatchAthleteValues = FormInput;

export function BatchAthleteSheet({
  open,
  onOpenChange,
  institutionName,
  submitLabel,
  isPending,
  error,
  onSubmit,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  institutionName: string;
  submitLabel: string;
  isPending: boolean;
  error: unknown;
  onSubmit: (values: BatchAthleteValues) => void;
}) {
  const form = useForm<FormInput>({
    resolver: zodResolver(schema),
    defaultValues: { start_date: todayISO(), athletes: [emptyAthlete()] },
  });
  const rows = useFieldArray({ control: form.control, name: "athletes" });

  useEffect(() => {
    if (open) form.reset({ start_date: todayISO(), athletes: [emptyAthlete()] });
  }, [form, open]);

  return (
    <FormSheet
      open={open}
      onOpenChange={onOpenChange}
      title="Alta en tanda"
      description={`Cada jugador se crea, queda afiliado a ${institutionName} desde la fecha de inicio y se añade a la plantilla del equipo.`}
      submitLabel={submitLabel}
      isPending={isPending}
      error={error}
      onSubmit={form.handleSubmit((values) => onSubmit(values))}
    >
      <FormField
        label="Fecha de inicio de la afiliación"
        error={form.formState.errors.start_date?.message}
      >
        {(control) => (
          <Controller
            control={form.control}
            name="start_date"
            render={({ field }) => (
              <DatePicker
                {...control}
                value={field.value}
                onChange={field.onChange}
                placeholder="Selecciona la fecha de inicio"
              />
            )}
          />
        )}
      </FormField>

      <div className="space-y-3">
        {rows.fields.map((row, index) => (
          <div key={row.id} className="border-border bg-muted/30 space-y-3 border p-3">
            <div className="flex items-center justify-between gap-3">
              <p className="text-xs font-semibold uppercase tracking-[0.08em]">
                Jugador {index + 1}
              </p>
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                aria-label={`Quitar jugador ${index + 1}`}
                disabled={rows.fields.length === 1}
                onClick={() => rows.remove(index)}
              >
                <HugeiconsIcon icon={Delete02Icon} strokeWidth={2} />
              </Button>
            </div>

            <div className="grid gap-3 sm:grid-cols-2">
              <FormField
                label="Nombres"
                error={form.formState.errors.athletes?.[index]?.first_name?.message}
              >
                <Input placeholder="Ada" {...form.register(`athletes.${index}.first_name`)} />
              </FormField>
              <FormField
                label="Apellidos"
                error={form.formState.errors.athletes?.[index]?.last_name?.message}
              >
                <Input placeholder="Lovelace" {...form.register(`athletes.${index}.last_name`)} />
              </FormField>
            </div>
            <div className="grid gap-3 sm:grid-cols-2">
              <FormField
                label="Número de cédula"
                error={form.formState.errors.athletes?.[index]?.document_number?.message}
              >
                <Input
                  placeholder="0102030405"
                  {...form.register(`athletes.${index}.document_number`)}
                />
              </FormField>
              <FormField
                label="Fecha de nacimiento"
                error={form.formState.errors.athletes?.[index]?.birth_date?.message}
              >
                {(control) => (
                  <Controller
                    control={form.control}
                    name={`athletes.${index}.birth_date`}
                    render={({ field }) => (
                      <DatePicker
                        {...control}
                        value={field.value}
                        onChange={field.onChange}
                        placeholder="Selecciona la fecha"
                        maxDate={todayISO()}
                      />
                    )}
                  />
                )}
              </FormField>
            </div>

            <FormField label="Extranjero" hint="Documento no nacional.">
              {(control) => (
                <Controller
                  control={form.control}
                  name={`athletes.${index}.foreigner`}
                  render={({ field }) => (
                    <Switch
                      id={control.id}
                      checked={field.value}
                      onCheckedChange={field.onChange}
                    />
                  )}
                />
              )}
            </FormField>
          </div>
        ))}
      </div>

      <Button
        type="button"
        variant="outline"
        size="sm"
        className="justify-self-start"
        disabled={rows.fields.length >= 50}
        onClick={() => rows.append(emptyAthlete())}
      >
        <HugeiconsIcon icon={Add01Icon} strokeWidth={2} />
        Añadir jugador
      </Button>

      <FormMessage>
        Cada jugador se crea y se afilia en una sola operación. Si el fallo ocurrió a mitad, algunos
        jugadores pueden haberse registrado ya;{" "}
        <Link
          to="/athletes"
          className="underline underline-offset-4"
          onClick={() => onOpenChange(false)}
        >
          revisa la lista
        </Link>{" "}
        antes de reintentar.
      </FormMessage>
    </FormSheet>
  );
}
