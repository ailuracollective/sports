import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

import { DatePicker } from "@/components/app/date-picker";
import { FormField } from "@/components/app/form-field";
import { FormMessage } from "@/components/app/form-message";
import { FormSheet } from "@/components/app/form-sheet";
import { Input } from "@/components/shadcn/input";
import { Switch } from "@/components/shadcn/switch";
import { notifySuccess } from "@/lib/notify";
import { todayISO } from "@/lib/format";
import { athletes } from "../api";
import { athleteKeys } from "../queries";

const schema = z.object({
  first_name: z.string().trim().min(1, "Introduce los nombres").max(120),
  last_name: z.string().trim().min(1, "Introduce los apellidos").max(120),
  document_number: z.string().trim().min(1, "Introduce el número de documento").max(30),
  foreigner: z.boolean(),
  birth_date: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Selecciona una fecha"),
});

type Values = z.infer<typeof schema>;

export function AthleteSheet({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const queryClient = useQueryClient();
  const form = useForm<Values>({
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
        first_name: "",
        last_name: "",
        document_number: "",
        foreigner: false,
        birth_date: "",
      });
    }
  }, [form, open]);

  const create = useMutation({
    mutationFn: (values: Values) => athletes.create(values),
    onSuccess: (document) => {
      notifySuccess(
        "Jugador registrado",
        `${document.data.attributes.first_name} ${document.data.attributes.last_name} aún no tiene institución. Completa la afiliación cuando corresponda.`,
      );
      form.reset();
      void queryClient.invalidateQueries({ queryKey: athleteKeys.athletes });
      onOpenChange(false);
    },
  });

  return (
    <FormSheet
      open={open}
      onOpenChange={onOpenChange}
      title="Registrar jugador"
      description="La identidad se crea una vez. Después podrás afiliarlo a una institución y añadirlo a una plantilla."
      submitLabel="Registrar"
      isPending={create.isPending}
      error={create.error}
      onSubmit={form.handleSubmit((values) => create.mutate(values))}
    >
      <div className="grid grid-cols-2 gap-3">
        <FormField label="Nombres" error={form.formState.errors.first_name?.message}>
          <Input
            autoFocus
            placeholder="Mateo"
            aria-invalid={Boolean(form.formState.errors.first_name)}
            {...form.register("first_name")}
          />
        </FormField>
        <FormField label="Apellidos" error={form.formState.errors.last_name?.message}>
          <Input placeholder="Vinueza" {...form.register("last_name")} />
        </FormField>
      </div>

      <FormField
        label="Cédula"
        hint="Para extranjeros, el número de pasaporte u otro documento."
        error={form.formState.errors.document_number?.message}
      >
        <Input
          className="font-mono"
          placeholder="1723456789"
          inputMode="numeric"
          aria-invalid={Boolean(form.formState.errors.document_number)}
          {...form.register("document_number")}
        />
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
        hint="La edad se clasifica contra la fecha de referencia de cada temporada."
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

      <FormMessage>
        Registrar no afilia. El jugador queda sin institución hasta que completes ese paso.
      </FormMessage>
    </FormSheet>
  );
}
