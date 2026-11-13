import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

import { DatePicker } from "@/components/app/date-picker";
import { FormField } from "@/components/app/form-field";
import { FormSheet } from "@/components/app/form-sheet";
import { Input } from "@/components/shadcn/input";
import { notifySuccess } from "@/lib/notify";
import { seasons } from "../api";
import { seasonKeys } from "../queries";

const schema = z.object({
  name: z.string().trim().min(1, "Introduce un nombre").max(120),
  age_reference_date: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Selecciona una fecha"),
  start_date: z.string().optional().or(z.literal("")),
  end_date: z.string().optional().or(z.literal("")),
  juvenile_max_age: z
    .number()
    .int("Debe ser un número entero")
    .min(1, "Debe ser al menos 1")
    .max(100, "Debe ser como máximo 100")
    .optional(),
});

type Values = z.infer<typeof schema>;

export type SeasonSheetValues = Values;

export function SeasonSheet({
  open,
  onOpenChange,
  seasonId,
  initial,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  seasonId?: string;
  initial?: {
    name: string;
    age_reference_date: string;
    start_date: string;
    end_date: string;
    juvenile_max_age?: number | null;
  };
}) {
  const queryClient = useQueryClient();
  const editing = Boolean(seasonId);
  const initialRef = useRef(initial);
  initialRef.current = initial;
  const form = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: {
      name: "",
      age_reference_date: "",
      start_date: "",
      end_date: "",
      juvenile_max_age: undefined,
    },
  });

  useEffect(() => {
    if (!open) return;
    const values = initialRef.current;
    form.reset({
      name: values?.name ?? "",
      age_reference_date: values?.age_reference_date ?? "",
      start_date: values?.start_date ?? "",
      end_date: values?.end_date ?? "",
      juvenile_max_age: values?.juvenile_max_age ?? undefined,
    });
  }, [form, open]);

  const save = useMutation({
    mutationFn: (values: Values) =>
      editing
        ? seasons.update(seasonId ?? "", {
            name: values.name,
            age_reference_date: values.age_reference_date,
            start_date: values.start_date || undefined,
            end_date: values.end_date || undefined,
            juvenile_max_age: values.juvenile_max_age ?? null,
          })
        : seasons.create({
            name: values.name,
            age_reference_date: values.age_reference_date,
            start_date: values.start_date || undefined,
            end_date: values.end_date || undefined,
            juvenile_max_age: values.juvenile_max_age,
          }),
    onSuccess: (document) => {
      notifySuccess(
        editing ? "Temporada actualizada" : "Temporada creada",
        `${document.data.attributes.name} ya está en el registro.`,
      );
      void queryClient.invalidateQueries({ queryKey: seasonKeys.all });
      onOpenChange(false);
    },
  });

  return (
    <FormSheet
      open={open}
      onOpenChange={onOpenChange}
      title={editing ? "Editar temporada" : "Nueva temporada"}
      description="La fecha de referencia clasifica la edad; la edad máxima juvenil decide el distintivo del perfil del jugador."
      submitLabel={editing ? "Guardar temporada" : "Crear temporada"}
      isPending={save.isPending}
      error={save.error}
      onSubmit={form.handleSubmit((values) => save.mutate(values))}
    >
      <FormField label="Nombre" error={form.formState.errors.name?.message}>
        <Input
          autoFocus
          placeholder="2026"
          aria-invalid={Boolean(form.formState.errors.name)}
          {...form.register("name")}
        />
      </FormField>

      <FormField
        label="Fecha de referencia de edad"
        hint="Se usa para calcular la edad de cada jugador en esta temporada."
        error={form.formState.errors.age_reference_date?.message}
      >
        {(control) => (
          <Controller
            control={form.control}
            name="age_reference_date"
            render={({ field }) => (
              <DatePicker
                {...control}
                value={field.value}
                onChange={field.onChange}
                placeholder="Selecciona la fecha de referencia"
              />
            )}
          />
        )}
      </FormField>

      <div className="grid grid-cols-2 gap-3">
        <FormField label="Inicio" error={form.formState.errors.start_date?.message}>
          {(control) => (
            <Controller
              control={form.control}
              name="start_date"
              render={({ field }) => (
                <DatePicker
                  {...control}
                  value={field.value ?? ""}
                  onChange={field.onChange}
                  placeholder="Inicio"
                />
              )}
            />
          )}
        </FormField>
        <FormField label="Fin" error={form.formState.errors.end_date?.message}>
          {(control) => (
            <Controller
              control={form.control}
              name="end_date"
              render={({ field }) => (
                <DatePicker
                  {...control}
                  value={field.value ?? ""}
                  onChange={field.onChange}
                  placeholder="Fin"
                />
              )}
            />
          )}
        </FormField>
      </div>

      <FormField
        label="Edad máxima juvenil"
        hint="Opcional. Si se define, el perfil muestra si el jugador es juvenil según la edad en la fecha de referencia."
        error={form.formState.errors.juvenile_max_age?.message}
      >
        <Input
          type="number"
          min={1}
          max={100}
          placeholder="20"
          aria-invalid={Boolean(form.formState.errors.juvenile_max_age)}
          {...form.register("juvenile_max_age", {
            setValueAs: (value) => (value === "" ? undefined : Number(value)),
          })}
        />
      </FormField>
    </FormSheet>
  );
}
