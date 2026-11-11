import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect } from "react";
import { Controller, useFieldArray, useForm } from "react-hook-form";
import { z } from "zod";
import { Link } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import { Add01Icon, Delete02Icon } from "@hugeicons/core-free-icons";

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

const dateField = z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Selecciona una fecha");

const athleteRow = z.object({
  name: z.string().min(1, "Introduce un nombre").max(120),
  document_number: z.string().min(1, "Introduce el documento").max(30),
  foreigner: z.boolean(),
  birth_date: dateField,
});

const schema = z.object({
  start_date: dateField,
  athletes: z.array(athleteRow).min(1).max(50),
});

type FormInput = z.infer<typeof schema>;

const emptyAthlete = (): FormInput["athletes"][number] => ({
  name: "",
  document_number: "",
  foreigner: false,
  birth_date: "",
});

export type BatchAthleteDialogValues = FormInput;

export function BatchAthleteDialog({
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
  onSubmit: (values: BatchAthleteDialogValues) => void;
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
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90svh] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Alta en tanda</DialogTitle>
          <DialogDescription>
            Cada deportista se crea, queda afiliado a {institutionName} desde la fecha de inicio y
            se añade a la plantilla del equipo.
          </DialogDescription>
        </DialogHeader>

        <form className="space-y-4" onSubmit={form.handleSubmit((values) => onSubmit(values))}>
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
              <div key={row.id} className="bg-muted/30 space-y-3 rounded-2xl p-3">
                <div className="flex items-center justify-between gap-3">
                  <p className="text-sm font-medium">Deportista {index + 1}</p>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    aria-label={`Quitar deportista ${index + 1}`}
                    disabled={rows.fields.length === 1}
                    onClick={() => rows.remove(index)}
                  >
                    <HugeiconsIcon icon={Delete02Icon} strokeWidth={2} />
                  </Button>
                </div>

                <div className="grid gap-3 sm:grid-cols-2">
                  <FormField
                    label="Nombre"
                    error={form.formState.errors.athletes?.[index]?.name?.message}
                  >
                    <Input
                      placeholder="Ada Lovelace"
                      {...form.register(`athletes.${index}.name`)}
                    />
                  </FormField>
                  <FormField
                    label="Número de cédula"
                    error={form.formState.errors.athletes?.[index]?.document_number?.message}
                  >
                    <Input
                      placeholder="0102030405"
                      {...form.register(`athletes.${index}.document_number`)}
                    />
                  </FormField>
                </div>

                <div className="grid gap-3 sm:grid-cols-2">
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
              </div>
            ))}
          </div>

          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={rows.fields.length >= 50}
            onClick={() => rows.append(emptyAthlete())}
          >
            <HugeiconsIcon icon={Add01Icon} strokeWidth={2} />
            Añadir deportista
          </Button>

          {error ? (
            <>
              <ErrorNotice error={error} />
              <p className="text-muted-foreground text-xs">
                Si el fallo ocurrió a mitad, algunos deportistas pueden haberse registrado ya.{" "}
                <Link
                  to="/athletes"
                  className="underline underline-offset-4"
                  onClick={() => onOpenChange(false)}
                >
                  Revisa la lista
                </Link>{" "}
                antes de reintentar.
              </p>
            </>
          ) : null}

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
