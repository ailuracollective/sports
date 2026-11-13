import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

import { DatePicker } from "@/components/app/date-picker";
import { FormField } from "@/components/app/form-field";
import { FormMessage } from "@/components/app/form-message";
import { FormSheet } from "@/components/app/form-sheet";
import { Input } from "@/components/shadcn/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/shadcn/select";
import { Switch } from "@/components/shadcn/switch";
import { notifySuccess } from "@/lib/notify";
import { todayISO } from "@/lib/format";
import { institutions } from "@/features/organization/api";
import { organizationKeys } from "@/features/organization/queries";
import { athletes } from "../api";
import { athleteKeys } from "../queries";

const schema = z
  .object({
    first_name: z.string().trim().min(1, "Introduce los nombres").max(120),
    last_name: z.string().trim().min(1, "Introduce los apellidos").max(120),
    document_number: z.string().trim().min(1, "Introduce el número de documento").max(30),
    foreigner: z.boolean(),
    birth_date: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Selecciona una fecha"),
    institution_id: z.string().optional(),
    start_date: z.string().optional(),
  })
  .refine(
    (values) =>
      !values.institution_id ||
      (values.start_date && /^\d{4}-\d{2}-\d{2}$/.test(values.start_date)),
    { message: "Selecciona una fecha de inicio", path: ["start_date"] },
  );

type Values = z.infer<typeof schema>;

export function AthleteSheet({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const queryClient = useQueryClient();
  const institutionList = useQuery({
    queryKey: organizationKeys.allInstitutions,
    queryFn: institutions.all,
    enabled: open,
  });
  const institutionOptions =
    institutionList.data?.data
      .filter((item) => item.attributes.active)
      .map((item) => ({ id: item.id, name: item.attributes.name })) ?? [];

  const form = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: {
      first_name: "",
      last_name: "",
      document_number: "",
      foreigner: false,
      birth_date: "",
      institution_id: "",
      start_date: todayISO(),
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
        institution_id: "",
        start_date: todayISO(),
      });
    }
  }, [form, open]);

  const create = useMutation({
    mutationFn: (values: Values) =>
      athletes.create({
        first_name: values.first_name,
        last_name: values.last_name,
        document_number: values.document_number,
        foreigner: values.foreigner,
        birth_date: values.birth_date,
        ...(values.institution_id
          ? { institution_id: values.institution_id, start_date: values.start_date }
          : {}),
      }),
    onSuccess: (document) => {
      notifySuccess(
        "Jugador registrado",
        `${document.data.attributes.first_name} ${document.data.attributes.last_name} se registró correctamente.`,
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

      <FormField
        label="Institución (opcional)"
        hint="Si la seleccionas, el jugador queda afiliado desde la fecha de inicio."
        error={form.formState.errors.institution_id?.message}
      >
        {(control) => (
          <Controller
            control={form.control}
            name="institution_id"
            render={({ field }) => (
              <Select
                items={institutionOptions.map((institution) => ({
                  value: institution.id,
                  label: institution.name,
                }))}
                value={field.value || null}
                onValueChange={(value) => field.onChange(value ?? "")}
              >
                <SelectTrigger className="w-full" {...control}>
                  <SelectValue placeholder="Sin institución" />
                </SelectTrigger>
                <SelectContent>
                  {institutionOptions.map((institution) => (
                    <SelectItem key={institution.id} value={institution.id}>
                      {institution.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
          />
        )}
      </FormField>

      {form.watch("institution_id") ? (
        <FormField
          label="Fecha de inicio"
          hint="Desde cuándo pertenece a la institución seleccionada."
          error={form.formState.errors.start_date?.message}
        >
          {(control) => (
            <Controller
              control={form.control}
              name="start_date"
              render={({ field }) => (
                <DatePicker
                  {...control}
                  value={field.value ?? ""}
                  onChange={field.onChange}
                  placeholder="Selecciona la fecha de inicio"
                />
              )}
            />
          )}
        </FormField>
      ) : null}

      <FormMessage>
        La identidad se crea una vez. La afiliación es opcional y se puede completar después.
      </FormMessage>
    </FormSheet>
  );
}
